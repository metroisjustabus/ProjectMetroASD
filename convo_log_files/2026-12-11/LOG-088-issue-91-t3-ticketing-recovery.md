# LOG-088 — Issue #91, T3 Ticketing outage and recovery

## 2026-12-11T01:29:20Z — T3 verified

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)Execute only T3 in .ai/sdd/specs/031-integrated-failure-recovery/tasks.md. Follow its shared instructions. Confirm Notification is healthy, then stop only Ticketing. Verify fresh network and timetable requests still work and capture what the WebApp shows for the affected feature. Restore Ticketing and demonstrate a successful retry through that feature. Stop after T3.
~~~~

**Outcome:** Confirmed Notification healthy with broker connected and passenger Notifications HTTP 200. Stopped only Ticketing. The WebApp catalogue returned 503 and displayed “Tickets are temporarily unavailable” with “Try again.” Fresh network and Coimbra-B timetable requests returned 200. After restart and Core proxy readiness, clicking “Try again” returned a fresh catalogue 200 and restored four ticket cards. T3 complete. Stack restored; T4 did not start.

**Evidence:** `convo_log_files/2026-12-11/LOG-088-issue-91-t3-ticketing-recovery.md`

## Execution

Revision `3a37768`, branch `test/failure-validation-recovery-idempotency`, HTTPS origin `https://localhost:8443`, retained project `metro-91-t1-updated`. No `web`, `services` or `deploy` diffs from build revision `a064267`. Chromium used a fresh profile and a real Core passenger login against the live stack.

```bash
run=$(cat /tmp/metro-91-updated-active)
compose=(docker compose --env-file "$run/local.env" -p metro-91-t1-updated -f deploy/docker-compose.local.yml)
"${compose[@]}" ps
profile=$(mktemp -d "$run/browser-t3.XXXXXX")
"$HOME/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell" --no-sandbox --ignore-certificate-errors --disable-dev-shm-usage --remote-debugging-port=19237 --user-data-dir="$profile" about:blank
node /tmp/metro-91-t3.mjs "$run" | tee "$run/t3-checks.log"
```

The driver ran `docker compose … stop ticketing`, `ps -a --format '{{.Service}} {{.State}}'` and `start ticketing` with the same project arguments. Health probes read `http://localhost:8082/health` and `http://localhost:5001/health`. The readiness probe was `curl -ksS --max-time 8 -o /dev/null -w '%{http_code}' https://localhost:8443/api/ticketing/ticket-types`. After the probe passed, the driver cleared recorded responses and clicked the WebApp's “Try again,” asserting a new catalogue HTTP 200.

| Check | Observed result |
|---|---|
| Baseline and failure isolation | Notification health ok, broker connected, zero pending/failed deliveries or DLQ messages. Authenticated passenger Notification request HTTP 200 both before and during the outage. Only Ticketing exited. Core, HTTPS, Notification and RabbitMQ stayed running. |
| Affected WebApp | Fresh `GET /api/ticketing/ticket-types` returned 503. Chromium displayed “Tickets are temporarily unavailable.” and “Try again.” [Unavailable state](LOG-088-ticketing-unavailable.png) |
| Fresh network and timetable | `GET /api/stops`, Coimbra-B stop detail, line stop lists, and `GET /api/stops/ca49fd23-b99b-5e27-80b3-fff6be8b0a30/schedules` returned 200. Chromium rendered Coimbra-B scheduled services. |
| Retry | Ticketing restored. Once the Core proxy was ready, “Try again” issued a new catalogue request that returned 200 and displayed four cards and four enabled “Buy ticket” buttons. [Recovered catalogue](LOG-088-ticketing-recovered.png) |

An early retry after Ticketing's direct health check still got 503 through Core. The successful run waited for the Core proxy path, then verified a separate UI request. Earlier attempts also exposed local browser-driver issues during reload and when reusing a signed-in profile. The driver restored Ticketing on failure. Raw successful log: `/tmp/metro-91-updated.ThKcdy/t3-checks.log`. No purchase or replay was attempted. The restored stack remains running.
