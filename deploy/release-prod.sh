#!/usr/bin/env bash
# Blue/green release of the production environment (spec 036, docs/deploy-prod.md).
#
#   deploy/release-prod.sh <commit SHA>   release the images CI published for that commit; an
#                                         older SHA also works as a rollback
#   deploy/release-prod.sh --rollback     go back to the previous release (no build, data is kept)
#   deploy/release-prod.sh --status       show which release is live
#
# Visitors are moved only after the new colour is healthy and passes the smoke test (PD-04). Settings
# come from the environment: see the two docker-compose.prod*.yml files.
set -euo pipefail
cd "$(dirname "$0")"

export IMAGE_PREFIX="${IMAGE_PREFIX:-ghcr.io/metroisjustabus/projectmetroasd}"
PORT="${PROD_PORT:-8080}"
DRAIN_SECONDS="${DRAIN_SECONDS:-15}"
KEEP_BACKUPS=5

log() { echo "[$(date -u +%H:%M:%S)] $*"; }
die() { log "ERROR: $*" >&2; exit 1; }
infra() { docker compose -f docker-compose.prod.yml "$@"; }
caddy() { infra exec -T https "$@"; }
state() { caddy sh -c "cat /state/$1 2>/dev/null || true"; }
other() { [ "$1" = blue ] && echo green || echo blue; }

# Every container of one colour, also when the Compose variables are not set (rollback, status).
containers() { docker ps -a -q --filter "label=com.docker.compose.project=metro-prod-$1"; }
stop_colour() { local ids; ids="$(containers "$1")"; [ -z "$ids" ] || xargs docker stop <<< "$ids" > /dev/null; }

smoke_test() {
  local path body
  for path in "core-$1:5000/health" "ticketing-$1:5001/health" "notification-$1:8082/health"; do
    caddy wget -q -T 5 -O /dev/null "http://$path" || { log "smoke test failed: $path"; return 1; }
  done
  body="$(caddy wget -q -T 5 -O - "http://core-$1:5000/" || true)"
  grep -q 'id="root"' <<< "$body" || { log "smoke test failed: WebApp"; return 1; }
  body="$(caddy wget -q -T 5 -O - "http://core-$1:5000/api/lines" || true)"
  grep -q '"code":"L1"' <<< "$body" || { log "smoke test failed: lines"; return 1; }
}

write_upstreams() {
  caddy sh -c "printf 'CORE_UPSTREAM=core-$1:5000\nUI_UPSTREAM=core-$1:5000\nTICKETING_UPSTREAM=ticketing-$1:5001\nRELEASE=$2\n' > /state/$1.env"
}

# A 200 from the expected release ($2), with the security headers (spec 031), in the response headers $1.
good_headers() {
  grep -q 'HTTP/1.1 200' <<< "$1" && grep -qi "x-release: $2" <<< "$1" && grep -qi 'content-security-policy:' <<< "$1"
}

# Try the colour's Caddy configuration in a throwaway Caddy, so a mistake in it never reaches visitors.
check_entry_config() {
  local attempt ok=1
  docker run -d --rm --name metro-prod-preflight --network metro-prod -v metro-prod-state:/state:ro caddy:2-alpine \
    sh -c "set -a; . /state/$1.env; set +a; exec caddy run --config /state/$1.Caddyfile --adapter caddyfile" > /dev/null
  for attempt in 1 2 3 4 5; do
    sleep 1
    if good_headers "$(caddy wget -S -q -T 5 -O /dev/null http://metro-prod-preflight:8080/health 2>&1 || true)" "$IMAGE_TAG"; then ok=0; break; fi
    log "entry check $attempt: not ready"
  done
  docker rm -f metro-prod-preflight > /dev/null 2>&1 || true
  return "$ok"
}

# Point Caddy at a colour. /state is written first, so a restart of Caddy gives the same answer.
switch_to() {
  caddy sh -euc "
    cp /state/$1.Caddyfile /state/Caddyfile.new && mv /state/Caddyfile.new /state/Caddyfile
    cp /state/$1.env /state/active.env.new && mv /state/active.env.new /state/active.env
    echo $1 > /state/active
    set -a; . /state/active.env; set +a
    caddy reload --config /state/Caddyfile --adapter caddyfile" 2>&1 | grep -iE '"level":"error"|^Error' || true
}

# The public entry must answer with the expected release and with the security headers (spec 031).
verify_entry() {
  local want headers attempt
  want="$(state "$1.env" | sed -n 's/^RELEASE=//p')"
  for attempt in 1 2 3 4 5 6 7 8 9 10; do
    headers="$(curl -sS --max-time 5 -o /dev/null -D - "http://127.0.0.1:$PORT/health" 2> /dev/null | tr -d '\r' || true)"
    if good_headers "$headers" "$want"; then return 0; fi
    log "public check $attempt: not ready"
    sleep 1
  done
  log "the public entry does not answer with release $want"
  return 1
}

record() { caddy sh -c "echo '$(date -u +%Y-%m-%dT%H:%M:%SZ) $*' >> /state/history"; }

# PD-06: consistent copy of each database while the live colour keeps working.
backup() {
  docker run --rm -i -e TAG="$1" -e KEEP="$KEEP_BACKUPS" \
    -v metro-prod-core-data:/db/core -v metro-prod-ticketing-data:/db/ticketing \
    -v metro-prod-notification-data:/db/notification -v metro-prod-backups:/backups \
    alpine:3.24 sh -s <<'IN'
set -eu
[ -f /db/core/core.db ] || { echo "First release: nothing to back up"; exit 0; }
apk add -q --no-cache sqlite
dir="/backups/$(date -u +%Y%m%dT%H%M%SZ)-before-$TAG"
mkdir -p "$dir"
for s in core ticketing notification; do
  sqlite3 -bail -cmd '.timeout 10000' "/db/$s/$s.db" ".backup '$dir/$s.db'"
  [ "$(sqlite3 "$dir/$s.db" 'PRAGMA integrity_check')" = ok ]
done
ls -1d /backups/*/ | sort -r | tail -n +"$((KEEP + 1))" | xargs -r rm -rf
echo "Backup: $dir"
IN
}

release() {
  local tag="$1" active target image
  [[ "$tag" =~ ^[0-9a-f]{40}$ ]] || die "give the full 40-character commit SHA; tags such as 'latest' are not accepted (PD-03)"
  for name in PUBLIC_ORIGIN JWT_SECRET RABBITMQ_PASSWORD AUTH_STAFF_EMAIL AUTH_STAFF_PASSWORD; do
    [ -n "${!name:-}" ] || die "$name is not set in the production environment"
  done
  [ "${#JWT_SECRET}" -ge 32 ] || die "JWT_SECRET needs at least 32 characters"

  export IMAGE_TAG="$tag"
  for image in "$IMAGE_PREFIX" "$IMAGE_PREFIX-ticketing" "$IMAGE_PREFIX-notification"; do
    [ -n "${SKIP_PULL:-}" ] || docker pull -q "$image:$tag" > /dev/null || die "image $image:$tag was not published by CI"
    log "image $(docker image inspect "$image:$tag" --format '{{if .RepoDigests}}{{index .RepoDigests 0}}{{else}}{{.Id}}{{end}}')"
  done

  for volume in core-data ticketing-data notification-data backups; do docker volume create "metro-prod-$volume" > /dev/null; done
  infra up -d --wait --wait-timeout 120

  active="$(state active)"; target="$(other "${active:-green}")"
  log "live: ${active:-none}; releasing $tag on $target"
  backup "$tag"
  # The target colour is about to be replaced, so it is no longer something to roll back to.
  caddy rm -f "/state/$target.env"

  export COLOUR="$target"
  infra cp Caddyfile "https:/state/$target.Caddyfile" > /dev/null 2>&1
  if ! docker compose -p "metro-prod-$target" -f docker-compose.prod-app.yml up -d --wait --wait-timeout 120 \
    || ! smoke_test "$target" || ! write_upstreams "$target" "$tag" || ! check_entry_config "$target"; then
    docker compose -p "metro-prod-$target" -f docker-compose.prod-app.yml logs --tail 40 || true
    stop_colour "$target"
    caddy rm -f "/state/$target.env"
    record "FAILED $tag on $target, before the switch"
    die "release $tag failed before the switch; ${active:-nothing} is still live"
  fi

  switch_to "$target"
  if ! verify_entry "$target"; then
    if [ -n "$active" ]; then switch_to "$active"; verify_entry "$active" || log "check the public entry by hand"; fi
    stop_colour "$target"
    caddy rm -f "/state/$target.env"
    record "FAILED $tag on $target"
    die "release $tag failed after the switch; back to ${active:-nothing}"
  fi
  record "RELEASE $tag on $target"
  log "release $tag is live on $target"

  # Let open requests finish, then stop the previous version: only one may consume events. Its
  # containers stay, stopped, as the rollback target.
  if [ -n "$active" ]; then sleep "$DRAIN_SECONDS"; stop_colour "$active"; log "$active is stopped and ready for a rollback"; fi
}

rollback() {
  local active previous id deadline
  active="$(state active)"; [ -n "$active" ] || die "there is no release yet"
  previous="$(other "$active")"
  [ -n "$(state "$previous.env")" ] && [ -n "$(containers "$previous")" ] || die "there is no previous release to go back to; release an older SHA instead"
  log "rolling back from $active to $previous"
  # shellcheck disable=SC2046 # one argument per container id
  docker start $(containers "$previous") > /dev/null
  deadline=$((SECONDS + 120))
  for id in $(containers "$previous"); do
    until [ "$(docker inspect "$id" --format '{{.State.Health.Status}}')" = healthy ]; do
      [ "$SECONDS" -lt "$deadline" ] || { stop_colour "$previous"; die "$previous did not become healthy; $active is still live"; }
      sleep 1
    done
  done
  smoke_test "$previous" || { stop_colour "$previous"; die "$active is still live"; }
  switch_to "$previous"
  if ! verify_entry "$previous"; then switch_to "$active"; stop_colour "$previous"; die "rollback failed; $active is still live"; fi
  record "ROLLBACK to $(state "$previous.env" | sed -n 's/^RELEASE=//p') on $previous"
  sleep "$DRAIN_SECONDS"; stop_colour "$active"
  log "rollback finished: $previous is live"
}

# Rollback and status only need the running containers, not the secrets.
case "${1:-}" in
  --rollback) export RABBITMQ_PASSWORD="${RABBITMQ_PASSWORD:-unused}"; rollback ;;
  --status)
    export RABBITMQ_PASSWORD="${RABBITMQ_PASSWORD:-unused}"
    log "live: $(state active) $(state active.env | sed -n 's/^RELEASE=//p')"; state history ;;
  "") die "usage: release-prod.sh <commit SHA> | --rollback | --status" ;;
  *) release "$1" ;;
esac
