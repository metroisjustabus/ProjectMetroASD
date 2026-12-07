# Requirements - Ticket Purchase, Wallet and Expiry

## Traceability

| Spec requirement | Project requirement | Plan decision |
|---|---|---|
| TP-01 Service runs standalone | NFR4, NFR1, NFR7 | — |
| TP-02 Ticket types catalogue | FR10, AM-03, IN-02 | D1, D2 |
| TP-03 Authentication and role | FR1, `AGENTS.md` §6 | D3 |
| TP-04 Purchase | FR10 | D1 |
| TP-05 Idempotent purchase | NFR3, `AGENTS.md` §4 | D4 |
| TP-06 My tickets | FR11, `AGENTS.md` §6 | — |
| TP-07 Expiry | FR12, MI-07 | D5 |
| TP-08 Contract and CI | NFR8 | — |

## Functional Requirements

### TP-01 - Service runs standalone

- The Ticketing service reads its configuration from environment variables (`PORT`,
  `DB_PATH`, `JWT_SECRET`, `EXPIRY_INTERVAL`), opens its own SQLite file and applies versioned
  migrations at start-up.
- It does not need Core, Notification or RabbitMQ to start (NFR1).
- `GET /health` returns `200 {"status":"ok"}` when the database is reachable, otherwise `503`.
- Logs are structured (JSON) with request id, method, path, status and latency (NFR7).
- Acceptance: the service starts with an empty `DB_PATH`, creates the schema and answers `/health`.

### TP-02 - Ticket types catalogue

- `ticket_types` has `id`, `code` (UNIQUE), `name`, `price_cents` (INTEGER ≥ 0),
  `validity_hours` (INTEGER > 0), `max_journeys` (INTEGER > 0 or `NULL` = unlimited),
  `line_restriction_id` (logical id, nullable), `conditions` — the `Dados_Seed.md` columns plus
  `code` (D2) and `price_cents` instead of `price` (D1). No other column is added.
- Seeded with T1–T4 from `docs/seed/03-tarifario.md`; seeding is idempotent (re-running it
  creates no duplicates).
- `GET /api/ticket-types` is public and returns all ticket types.
- Acceptance: 4 types returned with the exact prices, validity and journeys of the seed.

### TP-03 - Authentication and role

- Protected endpoints require `Authorization: Bearer <JWT>`, HS256, signed with `JWT_SECRET`,
  with claims `sub` (user id), `role` (`PASSENGER` | `STAFF`) and `exp`.
- Missing, malformed, expired or wrongly signed token → `401`. Wrong role → `403`.
- The user id is always taken from `sub`, never from the body or query string.

### TP-04 - Purchase

- `POST /api/tickets` (role `PASSENGER`) with body `{"ticket_type_id": "<id>"}`.
- Creates a `passenger_tickets` row: `user_id` = `sub`, `purchase_timestamp` = now (UTC),
  `valid_until` = purchase + `validity_hours`, `remaining_journeys` = `max_journeys`
  (`NULL` if unlimited), `status` = `ACTIVE`.
- Unknown type → `404`. Invalid body → `400`.
- Response `201` with the ticket, including the price paid in cents.

### TP-05 - Idempotent purchase

- `Idempotency-Key` header is mandatory on purchase (missing → `400`).
- The key is stored with a `UNIQUE` constraint **in the same transaction** as the ticket (D4).
- Same user + same key + same payload → `200` with the original ticket, no new row.
- Same key + different payload (or different user) → `409 Conflict`.
- Acceptance: the same request sent twice, and 20 times concurrently, produces exactly one
  ticket.

### TP-06 - My tickets

- `GET /api/tickets/me` (role `PASSENGER`) returns only the caller's tickets, newest first, each
  with `status`, `valid_until`, `remaining_seconds` and `remaining_journeys`.
- Acceptance: passenger A never sees passenger B's tickets.

### TP-07 - Expiry

- A ticket is `EXPIRED` when `now ≥ valid_until` or `remaining_journeys = 0` (FR12).
- Status is computed on every read, so it is correct even before the job runs.
- A background job every `EXPIRY_INTERVAL` (default 60 s) persists `EXPIRED`; it is safe to run
  twice and never hard-deletes (MI-07).
- Acceptance: a ticket whose `valid_until` has passed is returned as `EXPIRED` and is stored as
  `EXPIRED` after one job run.

### TP-08 - Contract and CI

- The endpoints above are described in `contracts/openapi/ticketing.yaml`.
- CI runs `gofmt -l`, `go vet` and `go test` for `services/ticketing`; failures block the build.

## Non-functional Constraints

- Money in integer cents; timestamps UTC ISO-8601 `TEXT`; ids UUID `TEXT`; enums with `CHECK`.
- SQLite in WAL mode with `busy_timeout`; `PRAGMA foreign_keys = ON`.
- No new dependency without justification in the PR (expected: a SQLite driver, a JWT library,
  a UUID library).

## Evidence Requirements

Test output for TP-05 (sequential and concurrent), CI run, PR, AI log entry.

## Approval

Approved by João Canais on 2026-12-03.
