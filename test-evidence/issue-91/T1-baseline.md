# T1 — Local baseline

[Evidence index](README.md) · [Reproduction procedure](reproduce.md)

Command blocks in the historical records show what was executed. Temporary paths there are provenance. The reproduction procedure uses repository-relative helpers.

## Historical record LOG-095

[Exact prompt and outcome](../../convo_log_files/2026-12-10/LOG-095-issue-91-t1.md)

Revision `7eb231b`. The initial `cat .ai/sdd/specs/034-integrated-failure-recovery/.status` and directory listing showed the status file was missing. `docker compose version` returned 5.8.1. Approval was pending and the stack had not started.

## Historical record LOG-096

[Exact prompt and outcome](../../convo_log_files/2026-12-10/LOG-096-issue-91-t1-baseline.md)

## Setup and commands

Revision `7eb231b`, branch `test/failure-validation-recovery-idempotency`, service date 2026-12-10 Europe/Lisbon. Origin `https://localhost:8443`. Compose 5.8.1. Port and Docker checks ran with loopback and Docker access after the default sandbox denied it. Test accounts and secrets were generated locally and excluded from evidence.

```bash
ss -ltn | awk '$4 ~ /:(5000|5001|8082|8443|5672|15672)$/ {print; occupied=1} END {exit occupied}'
docker ps --format '{{.Names}} {{.Ports}}'
run=$(cat /tmp/metro-91-t1-active)
compose=(docker compose --env-file "$run/local.env" -p metro-91-t1 -f deploy/docker-compose.local.yml)
"${compose[@]}" up -d --build
"${compose[@]}" ps
for url in https://localhost:8443/health http://localhost:5001/health http://localhost:8082/health; do
  curl -kfSs --max-time 10 "$url"
done
curl -kfSs --max-time 10 https://localhost:8443/ -o "$run/index.html"
grep -o '<title>[^<]*</title>' "$run/index.html"
"${compose[@]}" exec -T rabbitmq rabbitmq-diagnostics -q ping
"${compose[@]}" exec -T rabbitmq rabbitmqctl list_queues name messages_ready messages_unacknowledged consumers
PYTHONDONTWRITEBYTECODE=1 python3 /tmp/metro-91-t1-check.py "$run/local.env"
node /tmp/metro-91-t1-cdp.mjs
"${compose[@]}" stop
"${compose[@]}" ps -a --format '{{.Service}} {{.State}}'
```

The Python driver uses `deploy/seed-demo.py`'s HTTPS cookie/CSRF client. It reads `/api/lines`, `/api/lines/{id}/stops`, `/api/trips?date=2026-12-10&line_id={id}`, `/api/trips/{id}/stop-schedules`, and `/api/stops/{id}/schedules?date=2026-12-10`. It logs in as seeded Staff, signs up and logs in as a fresh passenger, queries the Ticketing catalogue, wallet, Staff validation history and public occupancy, and creates and reads a trip-instance subscription plus the initial Notification list with a locally signed passenger JWT. The Chromium driver uses headless Chromium with local certificate checks disabled and CDP on port 19237, clicking Network → Browse stops → Coimbra-B and asserting a timetable row. Its first launch used an unavailable temporary helper, then passed with the self-contained driver.

## Results and coverage inventory

| Check | Actual observation |
|---|---|
| Compose and health | Five containers up. Core, Ticketing and Notification returned status ok, with Notification broker connected. Caddy served the application over HTTPS. |
| Network and timetables | Four lines, 32 L1 stops, 66 dated L1 trips, 32 stops on the selected trip and 178 Coimbra-B timetable rows. Chromium displayed the timetable. |
| Roles and Ticketing | HTTPS sessions returned STAFF and PASSENGER. Four ticket types, empty fresh-passenger wallet and empty Staff history. Occupancy was 0/80 with null updated_at. |
| Notification and RabbitMQ | Passenger subscription created and read successfully, zero baseline notifications. `notification.events` had 0 ready, 0 unacknowledged, 1 consumer. DLQ empty. |
| Notification WebApp | Blocked. `web/src/routes.js` lists no passenger Notification page, `web/src/pages/passenger/index.js` exports no Notification component, and `web/src/api/notification.js` contains only a comment. API success does not establish a healthy Notification UI. |
| Cleanup | All five containers exited after stopping the isolated project. Volumes retained. |

Fixtures: L1 ID `3af8344c-2177-5ba0-9f1f-e0f0086db37c`, trip `072732c0-ff5c-5dfb-92de-add1dd832aa6`, Coimbra-B `ca49fd23-b99b-5e27-80b3-fff6be8b0a30`, subscription `110bef5e-0f2f-42bc-b0d4-4a3fdf0d6192`. Local run output: `/tmp/metro-91-t1.2P8Ilo/checks.log` and `compose-up.log`.

Existing coverage inspected: Core `internal/api/network_test.go`, `trips_test.go` and `auth_test.go` cover trip queries, tracking and Staff history. Ticketing `internal/api/api_test.go`, `validations_test.go` and `occupancy_test.go` cover purchase replay, validation and occupancy. Notification `internal/api/api_test.go` and `internal/matcher/matcher_test.go` cover subscriptions, privacy, notification reads and deduplication. The Staff WebApp tests cover inspection and occupancy. The local Compose and `docs/failure-simulation.md` provide the broker fixture. Existing test suites were inventoried, not rerun for this baseline.

## Historical record LOG-097

[Exact prompt and outcome](../../convo_log_files/2026-12-10/LOG-097-issue-91-t1-verified.md)

## Commands and evidence

Revision `a064267`, branch `test/failure-validation-recovery-idempotency`, service date 2026-12-10 Europe/Lisbon. Origin `https://localhost:8443`. The initial `git status --short --branch` showed the test branch with a clean index and worktree. The earlier SDD and evidence files were already committed. `git merge --no-ff --no-commit develop` conflicted only in `docs/AI_LOGS.md`; the merge resolution preserved both histories. `git merge-base --is-ancestor develop HEAD` returned 0 before building.

```bash
ss -ltn | awk '$4 ~ /:(5000|5001|8082|8443|5672|15672)$/ {print; occupied=1} END {exit occupied}'
run=$(cat /tmp/metro-91-updated-active)
compose=(docker compose --env-file "$run/local.env" -p metro-91-t1-updated -f deploy/docker-compose.local.yml)
"${compose[@]}" up -d --build
"${compose[@]}" ps
for url in https://localhost:8443/health http://localhost:5001/health http://localhost:8082/health; do
  curl -kfSs --max-time 10 "$url"
done
curl -kfSs --max-time 10 https://localhost:8443/ -o "$run/index.html"
"${compose[@]}" exec -T rabbitmq rabbitmq-diagnostics -q ping
"${compose[@]}" exec -T rabbitmq rabbitmqctl list_queues name messages_ready messages_unacknowledged consumers
PYTHONDONTWRITEBYTECODE=1 python3 /tmp/metro-91-updated-check.py "$run/local.env" "$run/browser-fixture.json"
node /tmp/metro-91-updated-browser.mjs "$run/browser-fixture.json"
"${compose[@]}" stop
"${compose[@]}" ps -a --format '{{.Service}} {{.State}}'
```

The Python driver repeated the HTTPS and API checks described in LOG-096 on a new database and created a fresh subscription. Chromium used the real Core session, clicked Notifications, checked for an HTTP 200 JSON response and the passenger's empty state, then verified the Network timetable. Credentials, session tokens and the generated environment are excluded from evidence. Local run output: `/tmp/metro-91-updated.ThKcdy/{compose-up,checks,cleanup}.log`. The temporary Python and Chromium driver paths above are local to this run.

| Check | Actual observation |
|---|---|
| Compose/health | Five services started; Core, Ticketing and Notification returned ok; Notification reported broker connected. |
| Network and timetables | Four lines; 32 L1 stops; 66 dated L1 trips; 32 stops on the selected trip; 178 Coimbra-B timetable rows. Chromium rendered the timetable. |
| Roles and Ticketing | Staff and passenger authenticated; four ticket types; empty fresh-passenger wallet and Staff history; occupancy 0/80 with no observation. |
| Notification and RabbitMQ | Subscription created; passenger list empty at baseline. `notification.events` had 0 ready, 0 unacknowledged, 1 consumer; DLQ empty. Chromium rendered “You have no notifications yet.” from a real HTTP 200 API response. |
| Cleanup | All five containers exited after the isolated project was stopped; volumes retained. |

Fixtures: L1 ID `3af8344c-2177-5ba0-9f1f-e0f0086db37c`, dated trip `072732c0-ff5c-5dfb-92de-add1dd832aa6`, Coimbra-B `ca49fd23-b99b-5e27-80b3-fff6be8b0a30`, subscription `bb648f04-2e9d-4b9c-a3a2-be6e8659126c`. Existing coverage is inventoried in LOG-096. Neither outage nor replay scenarios were run during T1.

## Supporting artifacts

- [Before merge — checks.log](artifacts/t1/initial/checks.log)
- [Before merge — compose-up.log](artifacts/t1/initial/compose-up.log)
- [browser.log](artifacts/t1/initial/browser.log)
- [index.html](artifacts/t1/initial/index.html)
- [After merge — checks.log](artifacts/t1/after-merge/checks.log)
- [After merge — compose-up.log](artifacts/t1/after-merge/compose-up.log)
- [index.html](artifacts/t1/after-merge/index.html)
- [cleanup.log](artifacts/t1/after-merge/cleanup.log)
- [metro-91-t1-check.py](helpers/historical/metro-91-t1-check.py)
- [metro-91-t1-cdp.mjs](helpers/historical/metro-91-t1-cdp.mjs)
- [metro-91-updated-check.py](helpers/historical/baseline.py)
- [metro-91-updated-browser.mjs](helpers/historical/metro-91-updated-browser.mjs)

See the [artifact inventory](inventory.md) for all historical sources, deduplication and missing files.
