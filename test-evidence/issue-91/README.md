# Issue #91 evidence index for issue #34

The [issue #91 acceptance checklist](https://github.com/metroisjustabus/ProjectMetroASD/issues/91) has five criteria. The [SDD requirements](../../.ai/sdd/specs/034-integrated-failure-recovery/requirements.md) split them into R1–R6. The original task runs and the fresh-stack T6 repeat are recorded separately.

| Issue #91 acceptance criterion | Spec | Task and original revision | Recorded outcome and evidence |
|---|---|---|---|
| 1. Network and timetables remain available during separate Notification and Ticketing outages. The WebApp communicates unavailability. | R1, R3 | [T2](T2-notification-recovery.md) `a064267`, [T3](T3-ticketing-recovery.md) `3a37768` | Fresh network and timetable reads returned 200 in both outages. The affected features showed 503 fallback states. See the [Notification screenshot](artifacts/t2/notification-unavailable.png), [Ticketing screenshot](artifacts/t3/ticketing-unavailable.png) and [T6 repeat](T6-handoff.md#historical-record-log-093) at `4ba71ef`. |
| 2. Services recover and Notification processes messages queued during its outage. | R2, R3 | [T2](T2-notification-recovery.md) `a064267`, [T3](T3-ticketing-recovery.md) `3a37768` | A queued event reached the intended passenger as one SENT notice. A fresh catalogue retry returned 200. See [R2 recovery](artifacts/t2/notification-recovered.png), [R3 recovery](artifacts/t3/ticketing-recovered.png) and the [T6 repeat](T6-handoff.md#historical-record-log-093) at `4ba71ef`. |
| 3. Identical purchase and validation retries have one persisted effect each. A changed payload follows the conflict contract. | R4 | [T4](T4-ticketing-idempotency.md) `ff215a7` | Both sequences returned 201, 200 and 409. The wallet retained one ticket. One accepted validation consumed one journey and incremented only the original trip's occupancy. Compare [original responses](artifacts/t4/purchase-responses.jsonl) and [T6 responses](artifacts/t6/successful/idempotency.jsonl) at `4ba71ef`. |
| 4. Exact redelivery and equivalent messages produce one notification per intended passenger and occurrence/type. | R5 | [T5](T5-notification-deduplication.md) `ab1ad53` | Consumer logs and per-passenger reads show no added row for either replay. A distinct occurrence added one row per subscriber. The unsubscribed control received none. Compare [original deliveries](artifacts/t5/notification-deliveries.jsonl) and [T6 deliveries](artifacts/t6/successful/deduplication.jsonl) at `4ba71ef`. |
| 5. Document reproducibility, results and known limitations, including broker downtime. | R6 | [T1](T1-baseline.md) `7eb231b` and `a064267`, [T6](T6-handoff.md) `4ba71ef` | T1 records the approval blocker, the missing Notification UI, and the post-merge healthy baseline. T6 repeated R1–R5 from fresh volumes, retained the earlier attempt that hit signup throttling, and recorded tests and cleanup. See the [reproduction procedure](reproduce.md) and [artifact inventory](inventory.md). |

## Review boundaries

RabbitMQ stayed online during the Notification outage. The evidence covers accepted broker publishes queued while the consumer was stopped. It does not establish whether publishes attempted while RabbitMQ is offline are later delivered. Exact replay was deliberate republication of the same serialized envelope. A broker-forced redelivery after a lost acknowledgement was not induced.

The [inventory](inventory.md) lists historical sources, deduplicated artifacts, and the missing initial Chromium helper. The signup-rate-limited T6 attempt has an empty deduplication JSONL because it stopped during account setup. Its successful replacement and the observed error are documented in the [T6 report](T6-handoff.md).

## PR #119 review

The [launcher verification on integrated develop](launcher-review-run.md) records the exact runtime and test harness, the R6 result and cleanup. The [review decisions](review-119.md) record the numbering map and the proposed decision about keeping the shared evidence folder.
