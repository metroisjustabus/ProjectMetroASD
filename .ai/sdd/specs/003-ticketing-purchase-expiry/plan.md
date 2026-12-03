# Plan - Ticket Purchase, Wallet and Expiry

## Objective

Bring up the Ticketing & Occupancy service and implement FR10–FR12 with idempotent purchase
(NFR3), following `AGENTS.md` §3–§6 and `docs/architecture.md`.

## Proposed Decisions

Each item is an open point in the current documentation. The agent recommends an option but
does **not** decide; a human must approve or change each one.

| ID | Question | Where it is open | Recommendation |
|---|---|---|---|
| D1 | Price column: `price` DECIMAL (`Dados_Seed.md`) or `price_cents` INTEGER (`AGENTS.md` §5.4, `docs/seed/03-tarifario.md`)? | `docs/seed/README.md` "Por decidir" #4 | `price_cents` INTEGER, as `AGENTS.md` requires. Update `Dados_Seed.md` in the same PR. |
| D2 | `ticket_types` has no `code` column in `Dados_Seed.md`, but the seed refers to types as T1–T4. | `AGENTS.md` §5.2 | Add `code TEXT UNIQUE` (T1–T4) so seed rows are referenced by code. Update `Dados_Seed.md`. |
| D3 | How does Ticketing verify JWTs issued by Core? | `docs/architecture.md` open question 4 | HS256 with a shared secret in env var `JWT_SECRET`; claims `sub` (user id) and `role`. Core login (task 15, Rafa) must issue the same format. Tests mint their own tokens. |
| D4 | Purchase idempotency storage. `passenger_tickets` has no idempotency column. | `AGENTS.md` §4.2 | New table `purchase_requests(idempotency_key UNIQUE, user_id, request_hash, ticket_id, created_at)` inserted in the same transaction as the ticket. Same key + same payload → original ticket; different payload → `409`. |
| D5 | How is expiry applied (FR12)? | `services/ticketing/main.go` mentions an expiry job | Both: status is computed on every read (always correct) and a job every 60 s persists `EXPIRED`. |
| D6 | Seed of `passenger_tickets` needs a passenger `user_id`, but there are no seed users yet (task 10, Rafa). | `docs/seed/03-tarifario.md` | Seed only `ticket_types` now; seed passenger tickets once task 10 defines the test passenger id. |
| D7 | `TicketPurchased` / `TicketExpired` events need RabbitMQ (task 26) and a reliable publish (outbox, open question 3). | `docs/architecture.md` | Out of scope here; add the events in a later spec once the broker and the outbox decision exist. |

## Work Sequence

1. Human approves the decisions above → `plan:approved`.
2. Write `requirements.md` (testable requirements per FR) → human approval.
3. Write `design.md` (endpoints, schema, transactions, OpenAPI) → human approval.
4. Write `tasks.md` → human approval (`tasks:approved`).
5. Implement on branch `feature/M3-ticketing-purchase` (issue #23), tests first for the
   idempotent purchase (same request twice and concurrently → one ticket).
6. PR to `develop`, AI log entry, `.status` → `implementation:done`.

## Validation Plan

- Unit tests for the domain rules (valid_until, remaining journeys, expiry).
- Store tests on a temporary SQLite file: duplicate key → same ticket; different payload → 409;
  N concurrent requests with one key → exactly one row.
- HTTP tests: no token → 401; STAFF token on passenger endpoint → 403; passenger only sees their
  own tickets (user id from the JWT, never from the request).
- Deliberate failure: remove the `UNIQUE` constraint locally and show the concurrency test fails.
- CI: new `services/ticketing` steps green.

## Evidence To Retain

Spec files and `.status` history, commits with `Issue #23` / `Fixes #23`, PR, CI run,
`docs/AI_LOGS.md` entry and `convo_log_files/` record with the prompts.

## Risks And Mitigations

| Risk | Mitigation |
|---|---|
| Core login (task 15) not ready | Ticketing only needs the JWT format (D3); tests mint tokens |
| Schema decisions change later | Versioned migrations; never edit an applied one |
| SQLite write contention under concurrency | WAL mode, `busy_timeout`, short transactions |

## Exit Criteria

FR10–FR12 requirements met with tests, idempotency tests passing (including concurrent), CI
green, PR approved by a human, AI log recorded.

## Approval

Approved by João Canais on 2026-12-03: all proposed decisions accepted as recommended.
