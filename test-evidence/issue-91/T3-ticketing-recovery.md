# T3 — Ticketing outage and recovery

[Evidence index](README.md) · [Reproduction procedure](reproduce.md)

Command blocks in the historical records show what was executed. Temporary paths there are provenance. The reproduction procedure uses repository-relative helpers.

## Historical record LOG-088

[Exact prompt and outcome](../../convo_log_files/2026-12-11/LOG-088-issue-91-t3-ticketing-recovery.md)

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
| Affected WebApp | Fresh `GET /api/ticketing/ticket-types` returned 503. Chromium displayed “Tickets are temporarily unavailable.” and “Try again.” [Unavailable state](artifacts/t3/ticketing-unavailable.png) |
| Fresh network and timetable | `GET /api/stops`, Coimbra-B stop detail, line stop lists, and `GET /api/stops/ca49fd23-b99b-5e27-80b3-fff6be8b0a30/schedules` returned 200. Chromium rendered Coimbra-B scheduled services. |
| Retry | Ticketing restored. Once the Core proxy was ready, “Try again” issued a new catalogue request that returned 200 and displayed four cards and four enabled “Buy ticket” buttons. [Recovered catalogue](artifacts/t3/ticketing-recovered.png) |

An early retry after Ticketing's direct health check still got 503 through Core. The successful run waited for the Core proxy path, then verified a separate UI request. Earlier attempts also exposed local browser-driver issues during reload and when reusing a signed-in profile. The driver restored Ticketing on failure. Raw successful log: `/tmp/metro-91-updated.ThKcdy/t3-checks.log`. No purchase or replay was attempted. The restored stack remains running.

## Supporting artifacts

- [t3-checks.log](artifacts/t6/successful/ticketing-outage.log)
- [t3-early-retry.log](artifacts/t3/t3-early-retry.log)
- [t3-first-attempt.log](artifacts/t3/t3-first-attempt.log)
- [t3-ticketing-unavailable.png](artifacts/t3/ticketing-unavailable.png)
- [t3-ticketing-recovered.png](artifacts/t3/ticketing-recovered.png)
- [metro-91-t3.mjs](helpers/historical/metro-91-t3.mjs)

See the [artifact inventory](inventory.md) for all historical sources, deduplication and missing files.
