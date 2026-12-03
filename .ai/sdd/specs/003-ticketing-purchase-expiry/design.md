# Design - Ticket Purchase, Wallet and Expiry

## Traceability

| Requirement | Design element |
|---|---|
| TP-01 | `main.go`, `internal/store/migrate.go`, `internal/api/health.go`, `internal/api/middleware.go` (logging) |
| TP-02 | migration `0001`, `internal/store/seed.go`, `GET /api/ticket-types` |
| TP-03 | `internal/api/auth.go` |
| TP-04, TP-05 | `internal/domain/ticket.go`, `internal/store/tickets.go` (`PurchaseTicket`), `POST /api/tickets` |
| TP-06 | `GET /api/tickets/me` |
| TP-07 | `domain.EffectiveStatus`, `store.ExpireTickets`, `internal/expiry/job.go` |
| TP-08 | `contracts/openapi/ticketing.yaml`, `.github/workflows/ci-docker.yml` |

## Design Summary

Layered service as in `docs/architecture.md`: `api` (Gin handlers, JWT, no business rules) →
`domain` (pure Go rules) → `store` (SQLite, transactions). Purchase idempotency is enforced by a
`UNIQUE` key in `purchase_requests`, written in the same transaction as the ticket.

## Components And Interfaces

| Method | Path | Auth | Request | Responses |
|---|---|---|---|---|
| GET | `/health` | public | — | `200 {"status":"ok"}`, `503` |
| GET | `/api/ticket-types` | public | — | `200 [TicketType]` |
| POST | `/api/tickets` | PASSENGER | header `Idempotency-Key`; `{"ticket_type_id"}` | `201 Ticket` (new), `200 Ticket` (replay), `400`, `401`, `403`, `404`, `409` |
| GET | `/api/tickets/me` | PASSENGER | — | `200 [Ticket]`, `401`, `403` |

`TicketType`: `id, code, name, price_cents, validity_hours, max_journeys|null, line_restriction_id|null, conditions`.
`Ticket`: `id, ticket_type_id, ticket_type_code, price_cents, purchase_timestamp, valid_until, remaining_journeys|null, status, remaining_seconds`.
Errors: `{"error": "<code>", "message": "<text>"}`.

JWT (D3): HS256, `JWT_SECRET`; claims `sub`, `role`, `exp`. Middleware sets `userID`/`role` in
the Gin context; `RequireRole("PASSENGER")` returns 403 otherwise.

## Data

Migration `services/ticketing/migrations/0001_ticket_types_and_tickets.sql`:

```sql
CREATE TABLE ticket_types (
  id TEXT PRIMARY KEY,
  code TEXT NOT NULL UNIQUE,                          -- D2
  name TEXT NOT NULL,
  price_cents INTEGER NOT NULL CHECK (price_cents >= 0),  -- D1
  validity_hours INTEGER NOT NULL CHECK (validity_hours > 0),
  max_journeys INTEGER CHECK (max_journeys IS NULL OR max_journeys > 0),
  line_restriction_id TEXT,                           -- logical id (Core), no FK
  conditions TEXT
);
CREATE TABLE passenger_tickets (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,                              -- logical id (Core), no FK
  ticket_type_id TEXT NOT NULL REFERENCES ticket_types(id),
  purchase_timestamp TEXT NOT NULL,
  valid_until TEXT NOT NULL,
  remaining_journeys INTEGER CHECK (remaining_journeys IS NULL OR remaining_journeys >= 0),
  status TEXT NOT NULL CHECK (status IN ('ACTIVE','EXPIRED'))
);
CREATE INDEX idx_passenger_tickets_user ON passenger_tickets(user_id);
CREATE TABLE purchase_requests (                      -- D4
  idempotency_key TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  request_hash TEXT NOT NULL,
  ticket_id TEXT NOT NULL REFERENCES passenger_tickets(id),
  created_at TEXT NOT NULL
);
CREATE TABLE schema_migrations (version TEXT PRIMARY KEY, applied_at TEXT NOT NULL);
```

Seed: T1–T4 inserted with `INSERT ... ON CONFLICT(code) DO NOTHING`.

Purchase transaction (`BEGIN IMMEDIATE`):
1. `SELECT` from `purchase_requests` by key. Found: same user and same `request_hash`
   (SHA-256 of `user_id|ticket_type_id`) → return stored ticket (replay); else → `ErrConflict`.
2. Load the ticket type (`ErrNotFound` if missing); compute ticket with `domain.NewTicket`.
3. `INSERT` ticket, `INSERT` purchase request, `COMMIT`.
4. If the insert hits the `UNIQUE` key (concurrent request won), roll back and go to step 1.

Expiry: `domain.EffectiveStatus(t, now)` is applied to every read;
`store.ExpireTickets(now)` runs
`UPDATE passenger_tickets SET status='EXPIRED' WHERE status='ACTIVE' AND (valid_until <= ? OR remaining_journeys = 0)`.

## Failure Handling

- SQLite: `_pragma=journal_mode(WAL)`, `busy_timeout(5000)`, `foreign_keys(1)`; one writer
  connection (`SetMaxOpenConns(1)`) so `BEGIN IMMEDIATE` serialises writers.
- No outbound calls in this spec; start-up depends on nothing external (NFR1).
- Panics recovered by Gin; errors logged with request id.

## Dependencies (to justify in the PR)

| Module | Why |
|---|---|
| `github.com/gin-gonic/gin` | Same HTTP framework as Core (stack) |
| `modernc.org/sqlite` | Pure-Go SQLite driver: works with `CGO_ENABLED=0` used by the Dockerfiles |
| `github.com/golang-jwt/jwt/v5` | Standard, maintained JWT verification |
| `github.com/google/uuid` | UUID ids (`AGENTS.md` §5.2) |

## Files Expected To Change

`services/ticketing/{go.mod,go.sum,main.go}`, `services/ticketing/internal/{api,domain,store,expiry}/*.go`
and tests, `services/ticketing/migrations/0001_*.sql`, `contracts/openapi/ticketing.yaml`,
`.github/workflows/ci-docker.yml`, `docs/planning/Dados_Seed.md` (D1, D2).

## Validation

Unit (domain), store (temp SQLite: replay, 409, 20 concurrent goroutines → 1 row), HTTP
(`httptest`: 401/403/ownership), CI job. Deliberate failure: drop the `PRIMARY KEY` on
`purchase_requests.idempotency_key` locally and show the concurrency test fails.

## Risks

`modernc.org/sqlite` must support Go 1.23; pick a version whose `go.mod` declares ≤ 1.23.

## Approval

Approved by João Canais on 2026-12-03, including the extra tables/columns and dependencies listed.
