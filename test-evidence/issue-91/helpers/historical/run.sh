#!/bin/bash
set -euo pipefail
umask 077
drivers=$(cd "$(dirname "$0")" && pwd)
old=$(cat /tmp/metro-91-updated-active)
old_compose=(docker compose --env-file "$old/local.env" -p metro-91-t1-updated -f deploy/docker-compose.local.yml)
run=$(mktemp -d /tmp/metro-91-t6.XXXXXX)
printf '%s\n' "$run" > /tmp/metro-91-t6-active
compose=(docker compose --env-file "$run/local.env" -p metro-91-t6-repeat -f deploy/docker-compose.local.yml)
browser_pid=''
cleanup() {
  set +e
  if [[ -n "$browser_pid" ]]; then kill "$browser_pid" 2>/dev/null; wait "$browser_pid" 2>/dev/null; fi
  "${compose[@]}" stop >>"$run/cleanup.log" 2>&1
  "${compose[@]}" ps -a --format '{{.Service}} {{.State}}' >>"$run/cleanup.log" 2>&1
  "${old_compose[@]}" start >>"$run/cleanup.log" 2>&1
  "${old_compose[@]}" ps --format '{{.Service}} {{.State}}' >>"$run/cleanup.log" 2>&1
}
trap cleanup EXIT
"${old_compose[@]}" stop >"$run/previous-stop.log" 2>&1
ss -ltn | awk '$4 ~ /:(5000|5001|8082|8443|5672|15672)$/ {print; occupied=1} END {exit occupied}'
{ printf 'AUTH_STAFF_EMAIL=staff-t6@example.test\nAUTH_STAFF_PASSWORD=T6-%s\nJWT_SECRET=%s\n' "$(openssl rand -hex 18)" "$(openssl rand -hex 32)"; printf 'RABBITMQ_USER=metro\nRABBITMQ_PASSWORD=%s\n' "$(openssl rand -hex 20)"; } > "$run/local.env"
"${compose[@]}" up -d --build >"$run/compose-up.log" 2>&1 || { tail -25 "$run/compose-up.log"; exit 1; }
for url in https://localhost:8443/health http://localhost:5001/health http://localhost:8082/health; do
  for ((i=0;i<60;i++)); do
    if curl -kfSs --max-time 2 "$url" >/dev/null 2>&1; then break; fi
    sleep .5
  done
  printf '%s ' "$url"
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
  "$HOME/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell" --no-sandbox --ignore-certificate-errors --disable-dev-shm-usage --remote-debugging-port=19237 --user-data-dir="$profile" about:blank >"$run/$scenario-chromium.log" 2>&1 &
  browser_pid=$!
  for ((i=0;i<35;i++)); do
    if curl -fsS http://127.0.0.1:19237/json/list >/dev/null 2>&1; then break; fi
    sleep .1
  done
  node "$drivers/$scenario.mjs" "$@" | tee "$run/$scenario.log"
  kill "$browser_pid" 2>/dev/null || true
  wait "$browser_pid" 2>/dev/null || true
  browser_pid=''
}
PYTHONDONTWRITEBYTECODE=1 python3 "$drivers/baseline.py" "$run/local.env" "$run/browser-fixture.json" | tee "$run/baseline.jsonl"
browser baseline-browser "$run/browser-fixture.json"
browser notification-outage "$run"
browser ticketing-outage "$run"
PYTHONDONTWRITEBYTECODE=1 python3 "$drivers/idempotency.py" "$run/local.env" "$run/replay-fixtures.json" > "$run/idempotency.jsonl"
tail -1 "$run/idempotency.jsonl"
PYTHONDONTWRITEBYTECODE=1 python3 "$drivers/deduplication.py" "$run/local.env" "$run/replay-fixtures.json" > "$run/deduplication.jsonl"
tail -1 "$run/deduplication.jsonl"
printf 'Repeat complete: %s\n' "$run"
