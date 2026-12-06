# Ticket Purchase, Wallet and Expiry

## Source

- Task plan ID: 23 (`docs/planning/Plano_Tarefas.md`)
- Issue: #23 — [Task 22][FR10][FR12] Implementar compra e expiração de bilhetes
- Milestone: M3
- Requirements: FR10, FR11, FR12, NFR3, NFR1, NFR7, AM-03, MI-07
- Owner: João Canais
- Priority: Alta

## Problem

`services/ticketing/` only contains placeholders. There is no ticketing database, no ticket
types, no way for a passenger to buy a ticket or see their tickets, and nothing marks a ticket
as expired. Every other ticketing feature (validation, occupancy, the web app store and wallet)
depends on this one.

## Intended Outcome

- The Ticketing service starts on its own, with its own SQLite database, versioned migrations
  and `GET /health` (NFR4, NFR7).
- Anyone can list the ticket types (`ticket_types`, AM-03).
- An authenticated passenger can buy a ticket. The request carries an `Idempotency-Key`; a
  retried request never creates a second ticket (FR10, NFR3).
- A passenger can list **their own** tickets with status, remaining validity and remaining
  journeys (FR11).
- A ticket becomes `EXPIRED` when `now ≥ valid_until` or `remaining_journeys = 0` (FR12).

## Candidate Scope

- Service skeleton: configuration from environment variables, SQLite, migrations, structured
  logs, `GET /health`.
- Migrations for `ticket_types` and `passenger_tickets` (+ idempotency storage for purchases).
- Seed of the 4 ticket types from `docs/seed/03-tarifario.md`.
- JWT verification and role check (`PASSENGER`) middleware.
- Endpoints: list ticket types, purchase, list my tickets.
- Expiry: computed on read and persisted by a periodic job.
- OpenAPI for these endpoints in `contracts/openapi/ticketing.yaml`.
- CI job that runs `gofmt`, `go vet` and `go test` for `services/ticketing`.

## Non-goals

- Ticket validation (spec 004) and occupancy (spec 005).
- Web app pages (spec 006).
- Real payment: the team removed the "simulated payment" assumption (A4); purchase only records
  the ticket.
- Publishing `TicketPurchased` / `TicketExpired` to RabbitMQ before the broker exists
  (task 26, Sofia). See decision D7 in the plan.
- Staff management of ticket types (CRUD).
- Per-service Docker image and compose changes (tasks 5–6, Rodrigo).

## Open Questions For Planning

See "Proposed Decisions" in `plan.md` (D1–D7). They are team decisions and must be approved
by a human before requirements are written.
