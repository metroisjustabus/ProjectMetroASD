# LOG-087 — Issue #91, T2 Notification outage and recovery

## 2026-12-10T21:43:36Z — T2 verified

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Execute only T2 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md. Follow its shared instructions. Stop Notification while RabbitMQ stays healthy. Verify network and timetable consultation, capture the unavailable state in the WebApp, and publish a matching event. After restarting Notification, prove the intended passenger received the queued notification. Record actual results and stop after T2.
~~~~

**Outcome:** Stopped only Notification. RabbitMQ stayed healthy and Chromium displayed the Notifications unavailable state with HTTP 503. Fresh network and Coimbra-B timetable requests returned HTTP 200. Published one persistent matching TripDelayed event. The queue moved from zero to one ready event with no consumers. After restart the same signed-in passenger saw the matching SENT notification. The queue drained and the DLQ remained empty. T2 is complete and the isolated stack is restored. T3 did not start.

**Evidence:** `convo_log_files/2026-12-10/LOG-087-issue-91-t2-notification-recovery.md`

## Execution

Revision `a064267`, branch `test/failure-validation-recovery-idempotency`, HTTPS origin `https://localhost:8443`, retained T1 project `metro-91-t1-updated`. Chromium used the T1 passenger with the real Core session and the existing trip-instance subscription. No service responses were mocked.

```bash
run=$(cat /tmp/metro-91-updated-active)
compose=(docker compose --env-file "$run/local.env" -p metro-91-t1-updated -f deploy/docker-compose.local.yml)
"${compose[@]}" start
"${compose[@]}" ps
"$HOME/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell" --no-sandbox --ignore-certificate-errors --disable-dev-shm-usage --remote-debugging-port=19237 --user-data-dir="$run/browser-t2" about:blank
node /tmp/metro-91-t2.mjs "$run" | tee "$run/t2-checks.log"
```

The driver ran `docker compose … stop notification`, `ps -a --format '{{.Service}} {{.State}}'`, `exec -T rabbitmq rabbitmq-diagnostics -q ping`, and `start notification` with the same project arguments. It queried `GET http://127.0.0.1:15672/api/queues/%2F/notification.events` and the matching DLQ endpoint. It published with `POST http://127.0.0.1:15672/api/exchanges/%2F/metro.events/publish`, routing key `TripDelayed`, content type `application/json` and delivery mode 2. Payload was based on `contracts/events/examples/TripDelayed.json`, with fresh event and disruption UUIDs and the actual Core trip, template, line and stop IDs. RabbitMQ returned `routed: true`. Credentials are excluded from evidence.

| Step | Observed result |
|---|---|
| Baseline | Passenger UUID `7a1c69be-44d9-4736-ad97-bcecac53cf75`, subscription UUID `bb648f04-2e9d-4b9c-a3a2-be6e8659126c`, target trip `072732c0-ff5c-5dfb-92de-add1dd832aa6`. Passenger list HTTP 200 and empty. Queue 0 ready, 0 unacknowledged, 1 consumer. |
| Notification stopped | Core, HTTPS, RabbitMQ and Ticketing remained running. RabbitMQ ping succeeded. Fresh WebApp `GET /api/notification/notifications` returned 503. Chromium displayed “Notifications are temporarily unavailable.” and “Try again.” [Unavailable state](LOG-087-notification-unavailable.png) |
| Network and timetable | Fresh WebApp stop and line-stop requests returned 200, including `GET /api/stops/ca49fd23-b99b-5e27-80b3-fff6be8b0a30/schedules`. Coimbra-B scheduled services rendered. |
| Queued delivery | Before publish: 0 ready, 0 unacknowledged, 0 consumers. After publish: 1 ready, 0 unacknowledged, 0 consumers. Event `cbd85280-cdb6-4ff1-9d08-51cc771b9455`, disruption `eb6a9716-bbb0-4649-9f40-24621f813255`. |
| Recovery | Notification health returned ok and broker connected. The same browser session returned HTTP 200 with exactly one notification, `d860fe41-155d-48b0-b35a-bb4202ac6cb4`, for the matching disruption with channel IN_APP and status SENT. Chromium rendered “Trip delayed” and “The 06:30 trip on 2026-12-10 is running 10 minutes late. Issue #91 T2 queued delay.” [Recovered state](LOG-087-notification-recovered.png) |
| Final broker state | 0 ready, 0 unacknowledged, 1 consumer; DLQ contained 0 messages. Stack left running with Notification restored. |

Local raw log and sanitized event payload: `/tmp/metro-91-updated.ThKcdy/t2-checks.log` and `/tmp/metro-91-updated.ThKcdy/t2-event.json`. This was a consumer outage with the broker up throughout. Ticketing outage and replay tests were outside T2.
