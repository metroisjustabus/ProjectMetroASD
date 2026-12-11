#!/usr/bin/env bash
# Portable launcher reconstructed from the successful T6 run. See ../reproduce.md.
set -euo pipefail
umask 077

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
cd "$(git rev-parse --show-toplevel)"
chromium=${CHROMIUM_BIN:?Set CHROMIUM_BIN to a headless Chromium executable}
[[ -x "$chromium" ]] || { printf 'Chromium executable not found: %s\n' "$chromium" >&2; exit 1; }
ss -ltn | awk '$4 ~ /:(5000|5001|8082|8443|5672|15672|19237)$/ { print; occupied=1 } END { exit occupied }'

run=$(mktemp -d "${EVIDENCE_TMPDIR:-${TMPDIR:-/tmp}}/metro-91.XXXXXX")
project="metro-91-$(openssl rand -hex 5)"
printf 'Project %s, local output %s\n' "$project" "$run"
mkdir "$run/drivers"
for name in baseline.py baseline-browser.mjs notification-outage.mjs ticketing-outage.mjs idempotency.py deduplication.py; do
  sed "s/metro-91-t6-repeat/$project/g" "$here/historical/$name" > "$run/drivers/$name"
done

{
  printf 'AUTH_STAFF_EMAIL=staff-issue91@example.test\nAUTH_STAFF_PASSWORD=T6-%s\nJWT_SECRET=%s\n' "$(openssl rand -hex 18)" "$(openssl rand -hex 32)"
  printf 'RABBITMQ_USER=metro\nRABBITMQ_PASSWORD=%s\n' "$(openssl rand -hex 20)"
} > "$run/local.env"

compose=(docker compose --env-file "$run/local.env" -p "$project" -f deploy/docker-compose.local.yml)
browser_pid=''
stop_browser() {
  if [[ -n "$browser_pid" ]]; then
    kill "$browser_pid" 2>/dev/null || true
    wait "$browser_pid" 2>/dev/null || true
    browser_pid=''
  fi
}
cleanup() {
  stop_browser
  "${compose[@]}" stop >> "$run/cleanup.log" 2>&1 || true
  "${compose[@]}" ps -a --format '{{.Service}} {{.State}}' >> "$run/cleanup.log" 2>&1 || true
}
trap cleanup EXIT
"${compose[@]}" up -d --build > "$run/compose-up.log" 2>&1

wait_http() {
  local url="$1"
  for ((i=0;i<60;i++)); do
    if curl -kfSs --max-time 2 "$url" >/dev/null 2>&1; then return; fi
    sleep .5
  done
  printf 'Timed out waiting for %s\n' "$url" >&2
  return 1
}
for url in https://localhost:8443/health http://localhost:5001/health http://localhost:8082/health; do
  wait_http "$url"
  curl -kfSs --max-time 5 "$url"
  printf '\n'
done
"${compose[@]}" exec -T rabbitmq rabbitmq-diagnostics -q ping
for ((i=0;i<30;i++)); do
  health=$(curl -fsS --max-time 2 http://localhost:8082/health)
  if [[ "$health" == *'"broker":"connected"'* ]]; then break; fi
  sleep 1
done
[[ "$health" == *'"broker":"connected"'* ]]
"${compose[@]}" exec -T rabbitmq rabbitmqctl list_queues name messages_ready messages_unacknowledged consumers

browser() {
  local scenario="$1"
  shift
  local profile
  profile=$(mktemp -d "$run/browser.XXXXXX")
  "$chromium" --no-sandbox --ignore-certificate-errors --disable-dev-shm-usage \
    --remote-debugging-port=19237 --user-data-dir="$profile" about:blank >"$run/$scenario-chromium.log" 2>&1 &
  browser_pid=$!
  wait_http http://127.0.0.1:19237/json/list
  node "$run/drivers/$scenario.mjs" "$@" | tee "$run/$scenario.log"
  stop_browser
}

PYTHONDONTWRITEBYTECODE=1 python3 "$run/drivers/baseline.py" "$run/local.env" "$run/browser-fixture.json" | tee "$run/baseline.jsonl"
browser baseline-browser "$run/browser-fixture.json"
browser notification-outage "$run"
browser ticketing-outage "$run"
PYTHONDONTWRITEBYTECODE=1 python3 "$run/drivers/idempotency.py" "$run/local.env" "$run/replay-fixtures.json" | tee "$run/idempotency.jsonl"
PYTHONDONTWRITEBYTECODE=1 python3 "$run/drivers/deduplication.py" "$run/local.env" "$run/replay-fixtures.json" | tee "$run/deduplication.jsonl"
