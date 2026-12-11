# Tasks - Ticket Purchase, Wallet and Expiry

Branch: `feature/M3-ticketing-purchase` (from `develop`) · Issue #23

## Implementation Order

T1 → T2 → T3 → T4 → T5 → T6 → T7 → T8 → T9

## Task Checklist

- [x] **T1 - Module and dependencies** (TP-01)
  - `go.mod` with gin, modernc.org/sqlite, golang-jwt/jwt/v5, google/uuid (versions compatible with Go 1.23).
  - Validation: `go build ./...`
- [x] **T2 - Migrations runner and 0001** (TP-01, TP-02)
  - Embedded SQL files, `schema_migrations`, applied in order once.
  - Validation: test that runs migrations twice on a temp DB.
- [x] **T3 - Domain rules** (TP-04, TP-07)
  - `NewTicket`, `EffectiveStatus`, `RemainingSeconds`.
  - Validation: table-driven unit tests (validity, unlimited journeys, 0 journeys, boundary `now == valid_until`).
- [x] **T4 - Seed of ticket types** (TP-02)
  - T1–T4 from `docs/seed/03-tarifario.md`, idempotent.
  - Validation: seed twice → 4 rows with the exact values.
- [x] **T5 - Store: purchase with idempotency** (TP-04, TP-05)
  - Transaction as in design; replay; 409; retry on UNIQUE violation.
  - Validation: same request twice → 1 ticket; different payload → conflict; 20 concurrent goroutines → 1 ticket.
- [x] **T6 - Store: list my tickets and expire job** (TP-06, TP-07)
  - Validation: ownership filter; `ExpireTickets` idempotent.
- [x] **T7 - API: JWT middleware, handlers, health, structured logs** (TP-01, TP-03, TP-04, TP-06)
  - Validation: `httptest` for 200/201/400/401/403/404/409 and ownership.
- [x] **T8 - main.go, expiry job, contract** (TP-01, TP-07, TP-08)
  - Env config, graceful start without external services; `contracts/openapi/ticketing.yaml`.
  - Validation: run binary, `curl /health`, `/api/ticket-types`.
- [x] **T9 - CI and data model doc** (TP-08, D1, D2)
  - CI job for `services/ticketing` (gofmt, vet, test); `Dados_Seed.md` updated (`price_cents`, `code`).
  - Deliberate failure: drop the key constraint locally, show the concurrency test failing, restore.

## Issue #23 acceptance evidence (2026-12-09)

Implemented in PR #50 (merged into `develop`). The issue stayed open because a merge into `develop`
does not close issues. Re-checked on `develop` @ `cc4f9aa`: `gofmt`, `go vet` and `go test ./...` for
`services/ticketing` pass (58 tests).

| Acceptance criterion | Tests |
|---|---|
| Uma compra válida cria o passenger_ticket correto. | `store` TestPurchaseCreatesTicket, TestSeedIsIdempotentWithExactValues; `domain` TestNewTicket (validade, viagens ilimitadas = NULL); `api` TestPurchaseIdempotentOverHTTP (201) |
| Compras inválidas não criam bilhetes inconsistentes. | `api` TestPurchaseValidation (sem chave 400, corpo inválido 400, tipo desconhecido 404), TestAuthentication (401/403); `store` TestPurchaseUnknownType, TestPurchaseSameKeyDifferentPayloadConflicts (409, nenhum bilhete novo) |
| Bilhetes expirados são identificados e revogados segundo as regras. | `domain` TestEffectiveStatus (limite `now == valid_until`, 0 viagens), TestRemainingSeconds; `store` TestExpireTicketsIsIdempotent (persiste EXPIRED); `expiry` TestRunRunsImmediatelyAndOnTicks; `api` TestMyTicketsOwnershipAndExpiry |
| Existem testes para compra, validade e expiração. | Os anteriores, mais TestPurchaseSameRequestTwice e TestPurchaseConcurrentSameKey (20 pedidos concorrentes → 1 bilhete, NFR3) |

A publicação do evento `TicketExpired` no RabbitMQ não faz parte desta issue: o tipo e o payload existem em `internal/events`, mas a ligação ao job de expiração pertence à #31.

## Completion Criteria

- All tasks checked; tests passing locally and in CI (NFR8), including duplicate and concurrent purchase.
- PR to `develop` with `Closes #23`; entry in `docs/AI_LOGS.md` + `convo_log_files/`.
- `.status` → `implementation:done`.

## Approval

Approved by João Canais on 2026-12-03 ("Aprovo as 5").
