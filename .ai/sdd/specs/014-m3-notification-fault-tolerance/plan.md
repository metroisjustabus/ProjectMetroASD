# Plan - M3 Notification Fault Tolerance

## Objective

Make the Notification service survive temporary failures without losing or duplicating
notifications, make permanent failures visible and recoverable, and prove the isolation of NFR1
with tests and a reproducible simulation.

## Proposed Decisions

1. **Error classes.** *Permanent:* invalid envelope or payload (`ErrInvalidEnvelope`,
   `domain.ErrInvalid`): straight to the DLQ, as today. *Temporary:* everything else (database
   errors, timeouts). Handlers mark this with a sentinel so the consumer can tell them apart.
2. **Retry of temporary errors (NFR2):** *open question 1* (in-process backoff vs broker retry
   queue). Either way: bounded (3 attempts), exponential backoff, then DLQ; safe because handling
   is idempotent (spec 013).
3. **Delivery with fallback (NFR2, MI-06).** Delivery goes through a `Sender` per channel.
   `IN_APP` cannot fail (stored = visible). `EMAIL` is simulated and can fail. A failed email
   leaves the notification `PENDING` while it is **still visible in-app** (the fallback channel).
4. **Resending `PENDING` (NFR2).** A background loop in Notification (every 30 s) re-delivers
   `PENDING` notifications older than 30 s with backoff per notification, up to a maximum of
   attempts. How attempts and the final failure are stored: *open question 2.* On startup it also
   picks up notifications left `PENDING` by a crash between storing and delivering.
5. **Observability (issue criterion 3, NFR7):** *open question 3.* Minimum: `/health` stays 200
   when the broker is down (NFR1) and adds counts (`pending_notifications`, `failed_deliveries`,
   `dlq_messages` when connected); every event sent to the DLQ and every given-up delivery is an
   `ERROR` log with `event_id` / `notification_id` and the reason.
6. **Isolation (NFR1, AGENTS.md 3.4).** Already true by design; this spec adds the proof:
   - tests: Notification starts and serves its API with the broker down; a failing store does not
     crash the consumer; the resender does not block the HTTP server;
   - simulation runbook with compose: stop Notification → Core/Ticketing keep answering, events
     wait in the queue and are notified once Notification is back; stop RabbitMQ → Notification
     `/health` 200 `disconnected`, reconnects; email failures → `PENDING`, resent.
7. **Failure injection for the simulation:** *open question 4.*

## Open Questions (need a human answer before `plan:approved`)

1. **Retry strategy for temporary handler errors:**
   - (a) **in-process** (recommended): the consumer calls the handler up to 3 times
     (0.5 s, 2 s, 5 s) before rejecting to the DLQ. Simple, testable without a broker; holds one
     of the 10 prefetch slots for at most ~8 s; a crash during the waits just means RabbitMQ
     redelivers.
   - (b) **broker retry queue**: `notification.events.retry` with a TTL that dead-letters back to
     the main queue, counting attempts in the `x-death` header. Survives restarts and holds no
     slot, but more topology and only testable with a real broker.
2. **How to record delivery attempts / final failure** (changes table 17 of Dados_Seed, so it
   needs approval):
   - (a) **new columns** `delivery_attempts INTEGER`, `last_delivery_error TEXT`,
     `next_attempt_at TEXT` via migration 0003; after the maximum the notification stays
     `PENDING` with attempts = max (= "given up") (recommended: enum untouched);
   - (b) add a `FAILED` status to the enum;
   - (c) no schema change: retry forever, no record of attempts.
3. **Recovery of permanent failures:**
   - (a) counts in `/health` + `ERROR` logs + a runbook (in `docs/architecture.md`) explaining how
     to inspect and move DLQ messages back with the RabbitMQ management UI (recommended);
   - (b) (a) plus a STAFF-only endpoint to list/replay DLQ messages and retry given-up
     notifications (more code, new endpoints).
4. **Failure injection:**
   - (a) env var `EMAIL_FAILURE_RATE` (0–1, default 0) in the simulated email sender, so failures
     can be shown live in compose (recommended);
   - (b) only fakes inside tests.

## Exit Criteria

Each of the four acceptance criteria of #32 is covered by an automated test or a documented,
repeatable simulation, with results recorded in tasks.md.

## Decisions (2026-12-06, Sofia)

1. **Retry:** in-process: first attempt plus 3 retries after 0.5 s, 2 s and 5 s, then DLQ.
2. **Schema:** migration 0003 adds `delivery_attempts`, `last_delivery_error` and `next_attempt_at`
   to `notifications` (table 17). The status enum is unchanged; "given up" = `PENDING` with
   `delivery_attempts` at the maximum.
3. **Recovery:** `/health` counts + `ERROR` logs with ids + a documented procedure for the DLQ.
   No new STAFF endpoints.
4. **Failure injection:** `EMAIL_FAILURE_RATE` env var (0–1, default 0).
