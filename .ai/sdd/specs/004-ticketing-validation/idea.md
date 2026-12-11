# Idempotent Ticket Validation

## Source

- Task plan ID: 24 (`docs/planning/Plano_Tarefas.md`)
- Issue: #29 — [Task 23][FR13][NFR3] Implementar API de validação idempotente
- Milestone: M3
- Requirements: FR13, FR14 (history data), NFR3, NFR2, AM-04, AM-05
- Owner: João Canais
- Priority: Crítica
- Depends on: spec 003 (service, tickets, JWT)

## Problem

Tickets cannot be validated. Without validation there is no journey consumption, no expiry by
journeys, and no data for occupancy (spec 005) or staff inspection (FR14).

## Intended Outcome

- A (simulated) validator sends `ticket_id`, `trip_instance_id`, `stop_id` and an
  `Idempotency-Key` (AM-04).
- In **one transaction** (`AGENTS.md` §4.3) the service checks the ticket is `ACTIVE` and within
  its validity, decrements `remaining_journeys` for journey-count tickets, and inserts the
  `ticket_validations` row (FR13).
- Same key + same payload → original result, no second effect. Same key + different payload →
  `409` (NFR3).
- The same ticket validated again for the same trip instance with a new key is stored as
  `DUPLICATE`: it consumes no journey and does not count for occupancy (AM-05).
- Invalid tickets (expired, no journeys left) are stored as `REJECTED` with a reason.

## Candidate Scope

- Migration for `ticket_validations` with `UNIQUE(idempotency_key)`.
- `POST` validation endpoint, plus a read endpoint of validation history per ticket / trip for
  staff (data for FR14; the UI is task 19).
- `internal/coreclient`: check that the trip instance exists in Core, with timeout, bounded
  retries with backoff and fallback (NFR2).
- Tests: same request twice, concurrent requests, last journey raced by two validators.

## Non-goals

- Occupancy calculation (spec 005), though validation will trigger it.
- Staff back-office UI (task 19).
- Real validator hardware.

## Open Questions For Planning

See D8–D12 in `plan.md`.
