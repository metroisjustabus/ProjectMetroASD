# Requirements - M3 Notification Fault Tolerance

Each requirement has an id used in tests and comments.

| ID | Requirement | Source |
|---|---|---|
| FT-01 | An invalid message (envelope or payload breaks the contract) is rejected to the DLQ on the first attempt, without retries. | NFR2, spec 011 |
| FT-02 | Any other handler error is retried in-process: up to 3 retries after 0.5 s, 2 s and 5 s. If the last one fails the message goes to the DLQ. | NFR2, decision 1 |
| FT-03 | If the service shuts down while waiting to retry, the message is returned to the queue (requeued), not sent to the DLQ. | NFR2, AM-15 |
| FT-04 | Retrying never duplicates effects: an event that succeeds after retries, or is redelivered, produces each notification once. | AM-15, AGENTS.md 4.4 |
| FT-05 | Delivery goes through one sender per channel. `IN_APP` always succeeds. `EMAIL` is simulated and fails with probability `EMAIL_FAILURE_RATE` (0–1, default 0; invalid values stop the service at startup with a clear error). | MI-06, decision 4 |
| FT-06 | A failed delivery leaves the notification `PENDING`, still visible in `GET /api/notifications` (in-app fallback), increments `delivery_attempts`, stores `last_delivery_error` and schedules `next_attempt_at`. | NFR2, decision 2 |
| FT-07 | A background resender re-delivers due `PENDING` notifications every 30 s, with backoff per notification (30 s doubling, max 10 min) and at most 5 attempts in total. After the 5th failure it stops and logs `ERROR` "delivery given up" with the notification id. | NFR2 |
| FT-08 | A notification left `PENDING` by a crash between storing and delivering is delivered by the resender (no notification is lost). | NFR2, AM-15 |
| FT-09 | The same notification is never delivered by two workers at once (claimed in the database before sending). | AM-12 |
| FT-10 | `/health` stays 200 when the broker is down and adds `pending_notifications`, `failed_deliveries` (given up) and, when connected, `dlq_messages`. | NFR1, NFR7, decision 3 |
| FT-11 | Every message sent to the DLQ is logged at `ERROR` with `event_id`, `event_type`, reason and number of attempts. | NFR7, decision 3 |
| FT-12 | The service starts and serves its REST API with the broker down; a failing database or sender never crashes the consumer or the resender. | NFR1, AGENTS.md 3.4 |
| FT-13 | A documented, repeatable simulation with docker compose shows: Notification down → others keep working and queued events are notified later; broker down → reconnection; email failures → resent; DLQ inspection and replay. | Issue #32 criteria 1, 3, 4 |

## Acceptance mapping (issue #32)

| Criterion | Covered by |
|---|---|
| Dependency down does not bring down unrelated services | FT-10, FT-12, FT-13 |
| Explicit retry/fallback strategy | FT-01…FT-09 |
| Permanent failures observable for recovery | FT-07, FT-10, FT-11, FT-13 |
| Failure tests or simulations | tests for every FT, FT-13 |
