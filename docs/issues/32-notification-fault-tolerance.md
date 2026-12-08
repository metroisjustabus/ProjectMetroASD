# Issue #32 — Fault tolerance in notifications (plan task 29, NFR1, NFR2)

**Spec:** `.ai/sdd/specs/014-m3-notification-fault-tolerance/` · **Log:** LOG-037 · **Branch:** `feature/M3-notification-fault-tolerance`

## What the issue asked for

Failures (broker down, a bad message, sending fails) must not lose notifications silently or affect
the rest of the system, and someone must be able to see and recover from them.

## What was done

- **Processing an event fails:**
  - Temporary errors are retried in the service 3 times (0.5 s, 2 s, 5 s), then the message goes to
    the dead-letter queue.
  - Invalid messages go straight to the dead-letter queue.
  - On shutdown, a message waiting for a retry is put back on the queue.
- **Delivering a notification fails:** a resender retries `PENDING` notifications every 30 s, with
  growing waits (30 s doubling, max 10 min) and at most 5 attempts.
  - Migration `0003` adds `delivery_attempts`, `last_delivery_error` and `next_attempt_at` to
    `notifications`. The status values are unchanged.
  - Two instances never send the same notification at once.
- **Failure simulation:** `EMAIL_FAILURE_RATE` (0–1) makes email sending fail randomly, for demos and tests.
- **Monitoring:**
  - `GET /health` also reports `pending_notifications`, `failed_deliveries` and `dlq_messages`;
  - failures are logged as `ERROR`.
- **Runbook:** `docs/failure-simulation.md` explains how to reproduce each scenario and how to
  recover messages from the dead-letter queue.

## What the team needs to know

- **`Dados_Seed.md` table 17** documents the three new columns.
- **`EMAIL_FAILURE_RATE`** is now in the compose file and `deploy/.env.example` (Rodrigo).
- There are no STAFF endpoints for recovery. It is done by hand, following the runbook.
