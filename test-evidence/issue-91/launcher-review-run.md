# PR #119 launcher verification

**R6 verified.** The documented launcher ran end to end on 2026-12-11 UTC and exited **0**. This run is separate from the [original T1–T6 evidence](README.md) and the [reviewer's independent run](https://github.com/metroisjustabus/ProjectMetroASD/pull/119#pullrequestreview-6299993018).

- Runtime source was a clean detached checkout of `origin/develop` at `d4e7d1edf2e676bec6cf703c1d68c8116bbd07d1`. The branch merge `f495ed5a8fa4c1227b646446b25560892cc92e96` has the same `deploy/`, `services/` and `web/` tree as that checkout. Only the issue #91 harness was copied into the clean checkout.
- The [tested launcher diff](artifacts/pr-119/launcher-tested.diff) is relative to the branch before the review fixes. The [environment and SHA-256 manifest](artifacts/pr-119/metadata.log) identifies the exact launcher and helper files tested. The runtime source was used without application patches.
- Linux x86_64, Docker Engine 29.10.1, Compose 5.8.1, Node 26.14.0, Python 3.14.10, curl, OpenSSL, iproute2 and headless Chrome 159 were available. The port preflight passed. The launcher built unique Compose project `metro-91-7129df7948` with fresh volumes.

From the temporary checkout root, `CHROMIUM_BIN` pointed to the locally installed Chrome headless shell. The command followed the [guide](reproduce.md).

```bash
CHROMIUM_BIN="$HOME/.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell" bash test-evidence/issue-91/helpers/reproduce.sh
```

| Scenario | Observed result |
|---|---|
| Baseline | Core, Ticketing and Notification returned healthy responses. HTTPS returned WebApp HTML. Chromium opened passenger Notifications and showed its healthy empty state, then rendered the Coimbra-B timetable. |
| Notification outage | Notifications returned 503 and showed the fallback. Fresh network and timetable reads returned 200. RabbitMQ stayed healthy and held one event while the consumer was stopped. After restart the intended passenger saw one matching SENT notification. The queue drained and the dead-letter queue stayed empty. |
| Ticketing outage | Ticket catalogue returned 503 and showed the fallback. Notification stayed available, and fresh network and timetable reads returned 200. After Ticketing recovered, clicking **Try again** returned 200 with four ticket cards and four enabled purchase buttons. |
| Purchase and validation | Both returned 201, 200 and 409 for first request, identical replay and changed payload respectively. One purchase and one accepted validation persisted. The validation consumed one journey and incremented occupancy only on the original trip. |
| Notification deduplication | The consumer ignored the exact replay and processed a different event ID with the same deduplication key without producing another notice. A distinct occurrence added one notice per subscribed passenger. The unsubscribed control received none and the dead-letter queue stayed empty. |

The [launcher transcript](artifacts/pr-119/launcher.log) records the HTTP statuses, queue observations, response identities and consumer outcomes. The [cleanup transcript](artifacts/pr-119/cleanup.log) records removal of six containers, five fresh volumes and the project network. Docker queries by project label after exit returned no containers, volumes or networks. Shared services were left alone. Local fixture files, browser profiles, cookies and credentials are excluded from the shared evidence.

RabbitMQ downtime and broker-forced redelivery after acknowledgement loss remain outside this launcher run. The reviewer's separate broker-outage observations are linked above.
