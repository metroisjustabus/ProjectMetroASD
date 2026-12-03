# Tasks - Idempotent Ticket Validation

Branch: `feature/M3-ticketing-validation` (from `develop`, after spec 003 is merged) · Issue #29

## Task Checklist

- [ ] **T1 - Migration 0002** (`ticket_validations`, `known_trips`) (TV-03, TV-07)
- [ ] **T2 - Domain `Validate`** (TV-02, TV-04, TV-05) — table-driven tests for ACCEPTED / DUPLICATE / REJECTED(EXPIRED, NO_JOURNEYS_LEFT).
- [ ] **T3 - Core client** (TV-07) — timeout 2 s, 3 attempts, backoff, cache fallback; tests with `httptest.Server` (200, 404, slow).
- [ ] **T4 - Store `ValidateTicket`** (TV-02, TV-03, TV-04) — one transaction; tests: same request twice, 20 concurrent same key, last-journey race, duplicate on same trip.
- [ ] **T5 - API** (TV-01, TV-05, TV-06, TV-08) — POST/GET handlers, STAFF only, error codes.
- [ ] **T6 - Contracts** — `ticketing.yaml` validations; `core.yaml` trip lookup (to confirm with task 20).
- [ ] **T7 - Deliberate failure** — decrement outside the transaction → race test fails; restore.

## Completion Criteria

Tests passing locally and in CI; PR with `Closes #29`; AI log; `.status` → `implementation:done`.

## Approval

Approved by João Canais on 2026-12-03 ("Aprovo as 5").
