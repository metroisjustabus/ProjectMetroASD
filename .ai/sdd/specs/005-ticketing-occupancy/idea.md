# Dynamic Trip Occupancy

## Source

- Task plan ID: 25 (`docs/planning/Plano_Tarefas.md`)
- Issue: #33 — [Task 24][FR15][FR17] Calcular ocupação dinamicamente
- Milestone: M3
- Requirements: FR15, FR16 (status data), FR17, AM-06, AM-07
- Owner: João Canais
- Priority: Alta
- Depends on: spec 004 (validations)

## Problem

There is no occupancy data. Staff cannot see real-time capacity (FR15) and passengers cannot see
whether a trip is full (FR16, UI in task 17).

## Intended Outcome

- `trip_occupancy` per trip instance, updated in the **same transaction** as each `ACCEPTED`
  validation (FR17). `DUPLICATE` and `REJECTED` never count (AM-05).
- `occupancy = clamp(accepted + manual_adjustment, 0, max_capacity)`,
  `remaining = max_capacity − occupancy`, status `LOW` < 50 %, `MEDIUM` 50–89 %, `FULL` ≥ 90 %
  (AM-06, AM-07, `docs/seed/04-ocupacao.md`). Thresholds configurable.
- Read endpoint for one trip and for several trips (passenger view and staff view).
- Staff can set `manual_adjustment` (AM-06).

## Candidate Scope

- Migration for `trip_occupancy`.
- Domain function for occupancy/status (pure Go, fully unit-tested).
- Update inside the validation transaction of spec 004.
- Endpoints: get occupancy, list occupancy for trips, staff manual adjustment.
- Seed of the manual adjustments in `docs/seed/04-ocupacao.md` (needs trip instance ids from Core).

## Non-goals

- UI (tasks 17 and 19).
- Alighting data (not available, AM-06).

## Open Questions For Planning

See D13–D15 in `plan.md`.
