# T6 — Final reproduction and issue #34 handoff

[Evidence index](README.md) · [Reproduction procedure](reproduce.md)

Command blocks in the historical records show what was executed. Temporary paths there are provenance. The reproduction procedure uses repository-relative helpers.

## Historical record LOG-091

[Exact prompt and outcome](../../.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)

Verified 2026-12-11 on `test/failure-validation-recovery-idempotency` at revision `4ba71ef`. The run used fresh Compose volumes in `metro-91-t6-repeat`, with Caddy serving the production WebApp at `https://localhost:8443`. All runtime checks used live services and real Core sessions.

| Spec criterion | Observed result | Evidence from the repeat |
|---|---|---|
| R1 · Notification failure isolation | Only Notification stopped. Chromium showed its unavailable message after HTTP 503. Fresh network reads and the Coimbra-B timetable returned HTTP 200 and rendered. | [Outage log](artifacts/t6/successful/notification-outage.log), [unavailable UI](artifacts/t2/notification-unavailable.png) |
| R2 · Notification recovery | RabbitMQ ping passed with Notification stopped. Its queue went from 0 to 1 ready message with 0 consumers. After restart the same signed-in passenger saw the matching in-app notification. The API returned HTTP 200 with one SENT row and the queue drained. | [Delivery log](artifacts/t6/successful/notification-outage.log), [published envelope](artifacts/t6/successful/t2-event.json), [recovered UI](artifacts/t6/successful/t2-notification-recovered.png) |
| R3 · Ticketing failure isolation and recovery | Only Ticketing stopped. The catalogue returned 503 and offered “Try again.” Fresh network and timetable reads, and passenger Notifications, returned 200. After Ticketing and the Core proxy were ready, the UI retry made a new HTTP 200 request and restored four ticket cards. | [Outage and retry log](artifacts/t6/successful/ticketing-outage.log), [unavailable UI](artifacts/t3/ticketing-unavailable.png), [recovered catalogue](artifacts/t3/ticketing-recovered.png) |
| R4 · Purchase and validation idempotency | Each independent sequence returned 201, 200 with the original result, and 409 for a different valid payload. Fresh reads showed one purchased ticket. One accepted validation consumed one journey and incremented only the original trip's occupancy. Both effects stayed unchanged after each replay and conflict. | [Request bodies, responses and persisted snapshots](artifacts/t6/successful/idempotency.jsonl) |
| R5 · Notification deduplication | The consumer ignored the exact replay by event ID. It processed the equivalent event with a distinct ID and reported zero newly notified and two already notified. A distinct occurrence added one SENT notice per subscriber. The unsubscribed control received none and the DLQ was empty. | [Envelopes, consumer log lines, queue readings and inboxes](artifacts/t6/successful/deduplication.jsonl) |
| R6 · Reproduction and limitations | Repeated the healthy baseline followed by R1–R5 on fresh volumes. Recorded commands, before/after evidence and cleanup. The repeat project was stopped with volumes retained. The earlier baseline project was restored. | [Baseline API results](artifacts/t6/successful/baseline.jsonl), [baseline browser log](artifacts/t6/successful/baseline-browser.log), [runner](helpers/historical/run.sh), [cleanup](artifacts/t6/successful/cleanup.log) |

## Reproduce the live checks

Run from the repository root with Docker Compose, Python 3, Node, OpenSSL and headless Chromium. The [runner](helpers/historical/run.sh) records the exact sequence used here. It assumes the retained T1 project's env-file location is recorded in `/tmp/metro-91-updated-active` (see [T1](T1-baseline.md)). On a host without that project, omit its stop/start and status commands. The repeat project name must be unused or have clean volumes. For a different project name, change it consistently in the runner, the two outage drivers and the deduplication driver. Use a fresh Chromium profile for each browser scenario.

```bash
bash convo_log_files/2026-12-11/LOG-091-evidence/run.sh
```

The runner stops the earlier project to free the published ports and restores it on exit. It generates short-lived local test identities, writes credentials into a private temporary directory and omits credentials and tokens from the evidence. The first combined run hit Core's signup rate limit during the deduplication setup. The successful clean repeat reused the two now-existing idempotency passengers as subscribers, created one unsubscribed control, and selected a different dated trip from the Notification outage scenario.

## Scope of verification

RabbitMQ stayed online throughout the Notification outage. The evidence proves that RabbitMQ accepted and queued a matching event while the consumer was offline and delivered it after the consumer returned. If RabbitMQ itself is offline, a producer cannot enqueue that publish at the time of the attempt. This repeat did not test eventual delivery, publisher retries, or loss for events produced while the broker was offline. The exact replay was deliberate republication of the same serialized envelope. A broker-forced redelivery after a lost acknowledgement was not induced. The run covered local Compose and in-app delay delivery. Deployment environments, simulated email and other event types were outside this repeat.

## Checks

- In each Go module, `test -z "$(gofmt -l .)"`, `go vet ./...`, `go vet -tags=integration ./...` and `go test -count=1 -race ./...` passed. Logs: [Core](artifacts/t6/successful/core-tests.log), [Ticketing](artifacts/t6/successful/ticketing-tests.log), [Notification](artifacts/t6/successful/notification-tests.log).
- In each module, `go test -p 1 -race -count=1 -tags=integration -run Integration ./...` passed against a disposable RabbitMQ virtual host with `RABBITMQ_URL` set locally. The vhost was removed afterward. Logs: [Core](artifacts/t6/successful/core-integration.log), [Ticketing](artifacts/t6/successful/ticketing-integration.log), [Notification](artifacts/t6/successful/notification-integration.log).
- In `web/`, `npm ci`, `npm run lint`, `NODE_OPTIONS=--no-experimental-webstorage npm test` (184 tests) and `npm run build` passed. A first test attempt found stale local dependencies missing the locked QR packages. `npm ci` restored them. The install's audit reported eight advisories. Dependency remediation was outside T6. [WebApp log](artifacts/t6/successful/web-tests.log)
- `git diff --check` passed. No implementation code changed.

## Supporting artifacts

- [Signup-rate-limited attempt — baseline.jsonl](artifacts/t6/signup-rate-limited/baseline.jsonl)
- [Signup-rate-limited attempt — baseline-browser.log](artifacts/t6/successful/baseline-browser.log)
- [Signup-rate-limited attempt — notification-outage.log](artifacts/t6/signup-rate-limited/notification-outage.log)
- [Signup-rate-limited attempt — ticketing-outage.log](artifacts/t6/successful/ticketing-outage.log)
- [Signup-rate-limited attempt — idempotency.jsonl](artifacts/t6/signup-rate-limited/idempotency.jsonl)
- [Signup-rate-limited attempt — deduplication.jsonl](artifacts/t6/signup-rate-limited/deduplication.jsonl)
- [Signup-rate-limited attempt — compose-up.log](artifacts/t6/signup-rate-limited/compose-up.log)
- [Signup-rate-limited attempt — previous-stop.log](artifacts/t6/signup-rate-limited/previous-stop.log)
- [Signup-rate-limited attempt — cleanup.log](artifacts/t6/signup-rate-limited/cleanup.log)
- [Signup-rate-limited attempt — t2-event.json](artifacts/t6/signup-rate-limited/t2-event.json)
- [Signup-rate-limited attempt — t2-notification-unavailable.png](artifacts/t2/notification-unavailable.png)
- [Signup-rate-limited attempt — t2-notification-recovered.png](artifacts/t6/signup-rate-limited/t2-notification-recovered.png)
- [Signup-rate-limited attempt — t3-ticketing-unavailable.png](artifacts/t3/ticketing-unavailable.png)
- [Signup-rate-limited attempt — t3-ticketing-recovered.png](artifacts/t3/ticketing-recovered.png)
- [Signup-rate-limited attempt — baseline-browser-chromium.log](artifacts/t6/signup-rate-limited/baseline-browser-chromium.log)
- [Signup-rate-limited attempt — notification-outage-chromium.log](artifacts/t6/signup-rate-limited/notification-outage-chromium.log)
- [Signup-rate-limited attempt — ticketing-outage-chromium.log](artifacts/t6/signup-rate-limited/ticketing-outage-chromium.log)
- [Successful repeat — baseline.jsonl](artifacts/t6/successful/baseline.jsonl)
- [Successful repeat — baseline-browser.log](artifacts/t6/successful/baseline-browser.log)
- [Successful repeat — notification-outage.log](artifacts/t6/successful/notification-outage.log)
- [Successful repeat — ticketing-outage.log](artifacts/t6/successful/ticketing-outage.log)
- [Successful repeat — idempotency.jsonl](artifacts/t6/successful/idempotency.jsonl)
- [Successful repeat — deduplication.jsonl](artifacts/t6/successful/deduplication.jsonl)
- [Successful repeat — compose-up.log](artifacts/t6/successful/compose-up.log)
- [Successful repeat — previous-stop.log](artifacts/t6/successful/previous-stop.log)
- [Successful repeat — cleanup.log](artifacts/t6/successful/cleanup.log)
- [Successful repeat — t2-event.json](artifacts/t6/successful/t2-event.json)
- [Successful repeat — t2-notification-unavailable.png](artifacts/t2/notification-unavailable.png)
- [Successful repeat — t2-notification-recovered.png](artifacts/t6/successful/t2-notification-recovered.png)
- [Successful repeat — t3-ticketing-unavailable.png](artifacts/t3/ticketing-unavailable.png)
- [Successful repeat — t3-ticketing-recovered.png](artifacts/t3/ticketing-recovered.png)
- [Successful repeat — baseline-browser-chromium.log](artifacts/t6/successful/baseline-browser-chromium.log)
- [Successful repeat — notification-outage-chromium.log](artifacts/t6/successful/notification-outage-chromium.log)
- [Successful repeat — ticketing-outage-chromium.log](artifacts/t6/successful/ticketing-outage-chromium.log)

See the [artifact inventory](inventory.md) for all historical sources, deduplication and missing files.
