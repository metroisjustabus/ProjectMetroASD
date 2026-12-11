# Tasks - Idempotent Ticket Validation

Branch: `feature/M3-ticketing-validation` (from `develop`, after spec 003 is merged) · Issue #29

## Task Checklist

- [x] **T1 - Migration 0002** (`ticket_validations`, `known_trips`) (TV-03, TV-07)
- [x] **T2 - Domain `Validate`** (TV-02, TV-04, TV-05) — table-driven tests for ACCEPTED / DUPLICATE / REJECTED(EXPIRED, NO_JOURNEYS_LEFT).
- [x] **T3 - Core client** (TV-07) — timeout 2 s, 3 attempts, backoff, cache fallback; tests with `httptest.Server` (200, 404, slow).
- [x] **T4 - Store `ValidateTicket`** (TV-02, TV-03, TV-04) — one transaction; tests: same request twice, 20 concurrent same key, last-journey race, duplicate on same trip.
- [x] **T5 - API** (TV-01, TV-05, TV-06, TV-08) — POST/GET handlers, STAFF only, error codes.
- [x] **T6 - Contracts** — `ticketing.yaml` validations; `core.yaml` trip lookup (to confirm with task 20).
- [x] **T7 - Deliberate failure** — decrement outside the transaction → race test fails; restore.

## Issue #29 acceptance evidence (2026-12-09)

Implemented in PR #51 (merged into `develop`). The issue stayed open because a merge into `develop`
does not close issues. Re-checked on `develop` @ `cc4f9aa`: `gofmt`, `go vet` and `go test ./...` for
`services/ticketing` pass (58 tests).

| Acceptance criterion | Tests |
|---|---|
| A primeira validação válida produz exatamente um resultado persistido. | `store` TestValidateAcceptsAndConsumesOneJourney (1 linha ACCEPTED, −1 viagem); `api` TestValidationHTTPFlow |
| A repetição com a mesma chave não cria validações duplicadas. | `store` TestValidateSameRequestTwice, TestValidateReplayReturnsOriginalRemaining; `api` TestValidationReplayKeepsOriginalRemainingJourneys |
| Conflitos ou reutilização inválida são tratados de forma explícita. | `store` TestValidateSameKeyDifferentPayloadConflicts (409), TestValidateDuplicateOnSameTrip e TestValidateSingleTicketAgainOnSameTripIsDuplicate (DUPLICATE, não consome viagem), TestValidateRejectsExpiredAndUnknown; `api` TestValidationRejectedExpiredHasReason, TestValidationKeyCheckedBeforeCore, TestValidationCoreFailures, TestValidationRequiresStaff |
| Existem testes de repetição e concorrência. | `store` TestValidateConcurrentSameKey (20 goroutines, mesma chave → 1 validação), TestValidateLastJourneyRace (última viagem disputada → só uma ACCEPTED) |

A unicidade é garantida na base de dados (`UNIQUE` na chave, inserida na mesma transação que o decremento), como pede o AGENTS.md §4.

## Completion Criteria

Tests passing locally and in CI; PR with `Closes #29`; AI log; `.status` → `implementation:done`.

## Approval

Approved by João Canais on 2026-12-03 ("Aprovo as 5").
