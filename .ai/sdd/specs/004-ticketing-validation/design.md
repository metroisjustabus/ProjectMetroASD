# Design - Idempotent Ticket Validation

## Traceability

| Requirement | Design element |
|---|---|
| TV-01 | `POST /api/validations`, `internal/api/validations.go` |
| TV-02, TV-04, TV-05 | `domain.Validate`, `store.ValidateTicket` (one transaction) |
| TV-03 | `ticket_validations.idempotency_key UNIQUE` + `request_hash` |
| TV-06 | occupancy lookup in the same transaction (spec 005) |
| TV-07 | `internal/coreclient` |
| TV-08 | `GET /api/validations` |

## Components And Interfaces

| Method | Path | Auth | Request | Responses |
|---|---|---|---|---|
| POST | `/api/validations` | STAFF | header `Idempotency-Key`; `{"ticket_id","trip_instance_id","stop_id"?}` | `201` new, `200` replay, `400`, `401`, `403`, `404` ticket, `409`, `422` trip unknown, `503` Core unavailable |
| GET | `/api/validations?ticket_id=…` / `?trip_instance_id=…` | STAFF | — | `200 [Validation]` |

`Validation`: `id, ticket_id, trip_instance_id, stop_id|null, validation_timestamp, status, remaining_journeys|null, reason|null, trip_full`.

Core contract (to add to `contracts/openapi/core.yaml`, agreed with task 20):
`GET /api/trips/{trip_instance_id}` → `200 {"id", ...}` or `404`.

## Data

Migration `0002_ticket_validations.sql`:

```sql
CREATE TABLE ticket_validations (
  id TEXT PRIMARY KEY,
  ticket_id TEXT NOT NULL REFERENCES passenger_tickets(id),
  trip_instance_id TEXT NOT NULL,          -- logical id (Core), no FK
  stop_id TEXT,                            -- logical id (Core), D12
  validation_timestamp TEXT NOT NULL,
  idempotency_key TEXT NOT NULL UNIQUE,
  request_hash TEXT NOT NULL,              -- detects same key + different payload (409)
  status TEXT NOT NULL CHECK (status IN ('ACCEPTED','REJECTED','DUPLICATE'))
);
CREATE INDEX idx_validations_ticket_trip ON ticket_validations(ticket_id, trip_instance_id);
CREATE TABLE known_trips (trip_instance_id TEXT PRIMARY KEY, confirmed_at TEXT NOT NULL); -- D11 cache
```

`request_hash` is an implementation column needed by `AGENTS.md` §4.1 (409 on different payload);
it is listed here for approval. `reason` is computed for the response, not stored (D9).

Transaction (`BEGIN IMMEDIATE`):
1. Look up key → replay (same hash) or `409`.
2. Load ticket (`404` if missing). Compute `EffectiveStatus`.
3. `domain.Validate(ticket, alreadyAcceptedOnTrip, now)` → `ACCEPTED` / `DUPLICATE` /
   `REJECTED(reason)`.
4. If `ACCEPTED` and journey-count: `UPDATE ... SET remaining_journeys = remaining_journeys - 1,
   status = CASE WHEN remaining_journeys - 1 = 0 THEN 'EXPIRED' ELSE status END
   WHERE id = ? AND remaining_journeys > 0`; 0 rows → `REJECTED(NO_JOURNEYS_LEFT)`.
5. If `ACCEPTED`: increment occupancy (spec 005).
6. Insert validation row, `COMMIT`. On `UNIQUE` violation (concurrent same key) → rollback, go to 1.

## Failure Handling

Core client (before the transaction): `http.Client{Timeout: 2s}`, 3 attempts, backoff
100 ms → 200 ms → 400 ms. `200` → record in `known_trips`; `404` → `422`; timeout/5xx after
retries → if `known_trips` has the id accept, else `503`. Base URL from `CORE_URL`.

## Files Expected To Change

`internal/coreclient/*`, `internal/domain/validation.go`, `internal/store/validations.go`,
`internal/api/validations.go`, tests, `migrations/0002_*.sql`, both OpenAPI files.

## Validation

Same request twice / 20 concurrent; last-journey race; duplicate on same trip; rejected
expired; fake Core (`httptest.Server`) returning 200, 404 and sleeping past the timeout.
Deliberate failure: move the decrement outside the transaction and show the race test fails.

## Risks

Core endpoint path must be confirmed with task 20 (Rafa); the client keeps it in one constant.

## Approval

Approved by João Canais on 2026-12-03, including the extra tables/columns and dependencies listed.

## Changes After Review (PR #51) — awaiting human approval

The PR #51 review (Rafasta236, 2026-12-04) found three gaps between this design and TV-03.
The fixes below are implemented on `feature/M3-ticketing-validation`; they change this approved
design and need a human to accept them.

1. **Key checked before Core.** The handler looks up the `Idempotency-Key` before calling Core
   (`store.FindValidation`). Known key + same payload → original response (`200`) without asking
   Core; known key + different payload → `409`. Before, a Core `404` turned a replay into a `422`.
   Step 1 of the transaction stays, for keys that arrive concurrently.
2. **Original response on replay.** New implementation column
   `ticket_validations.remaining_journeys_after INTEGER` (NULL = unlimited) stores the ticket's
   journeys right after the operation. Replays and the history read it instead of the ticket's
   current value. `reason` is still not stored (D9); it is recomputed from this column.
   The column is added to `0002_ticket_validations.sql`, which has not been applied outside
   this branch.
3. **D25 (proposed): validity is checked at decision time.** `now` is read after Core answers,
   immediately before the transaction, so a ticket that expires while Core is being asked is
   `REJECTED(EXPIRED)`. `validation_timestamp` stores that same instant. The alternative is the
   request's arrival time, which would accept a ticket that is already expired when the journey
   is consumed (up to ~6.3 s with the Core retries).

Tests: `TestValidationKeyCheckedBeforeCore`, `TestValidationReplayKeepsOriginalRemainingJourneys`,
`TestValidationUsesDecisionTime` (api) and `TestValidateReplayReturnsOriginalRemaining` (store).
The first and the last API tests fail against the previous handler.
