#!/bin/sh
# Spec 031 (issue #92, NFR3): runs the k6 purchase and validation tests against the local compose stack
# and counts the resulting rows in the Ticketing database. Demo scale (MI-08), local stack only.
#
#   docker compose --env-file deploy/.env -f deploy/docker-compose.local.yml up --build -d --wait
#   sh deploy/k6/run.sh [env-file] [compose-project]   # defaults: deploy/.env, metroisjustabus (the compose name)
#
# Each run signs up two passengers. The Core allows 5 sign-ups per IP every 15 minutes (spec 010), so
# after two runs a third answers 429: wait 15 minutes or restart the core container (the limit is in
# memory). The staff account is read from the env file (AUTH_STAFF_EMAIL / AUTH_STAFF_PASSWORD) and passed to
# k6 as environment variables; nothing is printed or written to disk.
set -eu
ENV_FILE=${1:-deploy/.env}
PROJECT=${2:-metroisjustabus}
# pwd -W gives a C:/... path on Git Bash for Windows (Docker Desktop); plain pwd elsewhere.
HERE=$(cd "$(dirname "$0")" && (pwd -W 2>/dev/null || pwd))
export MSYS_NO_PATHCONV=1
K6_IMAGE=grafana/k6:0.57.0
OUT=${OUT:-$(mktemp -d)}

value() { sed -n "s/^$1=//p" "$ENV_FILE" | tail -1; }
STAFF_EMAIL=$(value AUTH_STAFF_EMAIL)
STAFF_PASSWORD=$(value AUTH_STAFF_PASSWORD)
[ -n "$STAFF_EMAIL" ] && [ -n "$STAFF_PASSWORD" ] || { echo "AUTH_STAFF_EMAIL/PASSWORD missing in $ENV_FILE"; exit 1; }
export STAFF_EMAIL STAFF_PASSWORD

# k6 shares Caddy's network namespace, so https://localhost:8443 (the sign-in origin) is Caddy itself.
CADDY=$(docker compose -p "$PROJECT" -f "$HERE/../docker-compose.local.yml" ps -q https)
[ -n "$CADDY" ] || { echo "stack not running (project $PROJECT)"; exit 1; }

k6() {
  docker run --rm --network "container:$CADDY" -v "$HERE:/scripts:ro" \
    -e STAFF_EMAIL -e STAFF_PASSWORD -e KEY_MODE="${KEY_MODE:-same}" \
    "$K6_IMAGE" run --quiet --summary-trend-stats "min,med,p(95),max" "/scripts/$1"
}

db() {
  # Read-only queries on the Ticketing SQLite file (SELECT only).
  docker run --rm -v "${PROJECT}_ticketing-data:/data" python:3.12-slim python -c "
import sqlite3, sys
c = sqlite3.connect('/data/ticketing.db')
for q in sys.argv[1:]:
    print(q, '=>', c.execute(q).fetchone()[0])" "$@"
}

summary() { grep -o "$1 .*" "$OUT/$2.log" | tail -1 | sed 's/" source=console//'; }
results() {
  echo "  responses by status: $(grep -o 'RESULT [a-z]* status=[0-9]*' "$OUT/$1.log" | sort | uniq -c | tr -s ' ' | tr '\n' ';')"
  echo "  distinct ids returned: $(grep -o 'RESULT [a-z]* status=[0-9]* id=[^ ]*' "$OUT/$1.log" | sed 's/.*id=//' | sort -u | wc -l)"
}

echo "== k6 purchase (KEY_MODE=${KEY_MODE:-same})"
k6 purchase.js > "$OUT/purchase.log" 2>&1 || echo "  k6 checks failed (see $OUT/purchase.log)"
grep -E 'checks|http_req_duration|http_reqs' "$OUT/purchase.log" | sed 's/^ */  /'
results purchase
S=$(summary SUMMARY purchase); echo "  $S"
KEY=$(echo "$S" | sed -n 's/.*key=\([^ ]*\).*/\1/p'); USER_ID=$(echo "$S" | sed -n 's/.*user=\([^ ]*\).*/\1/p')
db "SELECT COUNT(*) FROM purchase_requests WHERE idempotency_key = '$KEY'" \
   "SELECT COUNT(*) FROM passenger_tickets WHERE user_id = '$USER_ID'" | sed 's/^/  db: /'

[ "${KEY_MODE:-same}" = distinct ] && exit 0

echo "== k6 validation"
k6 validation.js > "$OUT/validation.log" 2>&1 || echo "  k6 checks failed (see $OUT/validation.log)"
grep -E 'checks|http_req_duration|http_reqs' "$OUT/validation.log" | sed 's/^ */  /'
results validation
S=$(summary SUMMARY validation); echo "  $S"
KEY=$(echo "$S" | sed -n 's/.*key=\([^ ]*\).*/\1/p'); TICKET=$(echo "$S" | sed -n 's/.*ticket=\([^ ]*\).*/\1/p')
db "SELECT COUNT(*) FROM ticket_validations WHERE idempotency_key = '$KEY'" \
   "SELECT COUNT(*) FROM ticket_validations WHERE ticket_id = '$TICKET'" \
   "SELECT remaining_journeys FROM passenger_tickets WHERE id = '$TICKET'" | sed 's/^/  db: /'
echo "logs: $OUT"
