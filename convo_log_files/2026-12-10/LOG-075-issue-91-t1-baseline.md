# LOG-075 — Issue #91, T1 baseline

## 2026-12-10T21:22:39Z — T1 resumed

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Resume T1 for issue #91. I have recorded tasks:approved in the spec’s .status. Set it to implementation:in-progress and execute the healthy local baseline checks in tasks.md. Record the commands and actual results. Preserve the earlier blocker entry and append this outcome. Check off T1 only if the baseline passes. Stop before T2. Do not commit or push.
~~~~

**Outcome:** Entered `implementation:in-progress`. The isolated stack, Chromium network and timetable, Staff/passenger authentication, Ticketing and Notification API reads, and RabbitMQ checks passed. Notification has no passenger WebApp route or implemented client on this revision, so the complete healthy baseline for the affected UI could not be verified and T1 remains unchecked. Stopped the isolated stack with volumes retained. T2 did not start.

**Evidence:** `convo_log_files/2026-12-10/LOG-075-issue-91-t1-baseline.md`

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
