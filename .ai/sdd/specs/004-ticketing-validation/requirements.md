# Requirements - Idempotent Ticket Validation

## Traceability

| Spec requirement | Project requirement | Plan decision |
|---|---|---|
| TV-01 Validate a ticket | FR13, AM-04 | D8, D12 |
| TV-02 Atomic effect | NFR3, `AGENTS.md` §4.3 | — |
| TV-03 Idempotency key | NFR3, `AGENTS.md` §4.1–4.2 | — |
| TV-04 Duplicate on same trip | AM-05 | — |
| TV-05 Rejections | FR13, FR14 | D9 |
| TV-06 Full trips | AM-06 | D10 |
| TV-07 Trip check against Core | NFR2, §6 | D11 |
| TV-08 Validation history | FR14 | D8 |

## Functional Requirements

### TV-01 - Validate a ticket

- `POST /api/validations` (role `STAFF`) with `{"ticket_id", "trip_instance_id", "stop_id"?}`.
- Response contains the stored row: `id`, `status` (`ACCEPTED` | `REJECTED` | `DUPLICATE`),
  `validation_timestamp`, the ticket's `remaining_journeys` after the operation and, when
  rejected, a `reason` (response only, D9).

### TV-02 - Atomic effect

- Reading the ticket, checking status/validity/journeys, decrementing `remaining_journeys` and
  inserting the `ticket_validations` row happen in one `BEGIN IMMEDIATE` transaction.
- Decrement only for journey-count tickets (`remaining_journeys` not `NULL`); when it reaches 0
  the ticket becomes `EXPIRED` in the same transaction (FR12).
- Acceptance: two validators racing for the last journey with different keys → exactly one
  `ACCEPTED`, the other `REJECTED`, `remaining_journeys` = 0.

### TV-03 - Idempotency key

- `Idempotency-Key` header mandatory (missing → `400`), stored with `UNIQUE` on
  `ticket_validations.idempotency_key`.
- Same key + same payload → original response, no new row, no extra decrement.
- Same key + different payload → `409`.
- Acceptance: same request twice and 20 times concurrently → one row, one decrement.

### TV-04 - Duplicate on same trip

- A new key for a ticket that already has an `ACCEPTED` validation on the same
  `trip_instance_id` → row stored as `DUPLICATE`; no journey consumed; does not count for
  occupancy.

### TV-05 - Rejections

- Ticket unknown → `404` (no row). Ticket `EXPIRED`, past `valid_until` or with 0 journeys →
  `REJECTED` row (idempotent like any other) with reason `EXPIRED` or `NO_JOURNEYS_LEFT`.

### TV-06 - Full trips

- Validation on a trip whose occupancy is `FULL` is still accepted; response includes
  `"trip_full": true` (D10).

### TV-07 - Trip check against Core

- Before validating, Ticketing confirms the `trip_instance_id` exists through Core's REST API
  (`contracts/openapi/core.yaml`, agreed with task 20).
- Timeout 2 s per attempt, at most 3 attempts with exponential backoff.
- Fallback when Core is unreachable: trip ids confirmed before (local cache) are accepted;
  otherwise `503` and nothing is stored. Core answering 404 → `422` and nothing is stored.

### TV-08 - Validation history

- `GET /api/validations?ticket_id=…` or `?trip_instance_id=…` (role `STAFF`) lists rows newest
  first (data for FR14; the UI is task 19).

## Non-functional Constraints

As spec 003. The Core client never blocks service start-up (NFR1).

## Evidence Requirements

Tests for TV-02, TV-03 (sequential and concurrent), TV-04 and TV-07 (fake Core: ok, 404,
timeout); deliberate-failure run; CI run; PR; AI log entry.

## Approval

Approved by João Canais on 2026-12-03.
