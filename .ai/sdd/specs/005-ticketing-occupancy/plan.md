# Plan - Dynamic Trip Occupancy

## Objective

Implement FR15/FR17 in the Ticketing service, fed by validations from spec 004.

## Proposed Decisions

| ID | Question | Where it is open | Recommendation |
|---|---|---|---|
| D13 | Who owns `trip_occupancy`: Ticketing or Core? | `docs/architecture.md` open question 6 | Ticketing only (as `AGENTS.md` §3). Core and the web app read it through the Ticketing API. |
| D14 | Where does `max_capacity` come from? | AM-06 "max-capacity attribute"; seed uses 80 | Env var `DEFAULT_MAX_CAPACITY=80`, stored per row when the row is created; Core can provide a per-trip value later. |
| D15 | Is the occupancy endpoint public? | IN-02 makes consultation public | Read endpoints public (passengers see status, FR16); manual adjustment requires `STAFF`. |

## Work Sequence

1. Human approves D13–D15 → `plan:approved` (after spec 004 `plan:approved`).
2. `requirements.md` → `design.md` → `tasks.md`, each approved by a human.
3. Implement on `feature/M3-ticketing-occupancy` (issue #33).
4. PR to `develop`, AI log entry, `.status` → `implementation:done`.

## Validation Plan

- Table-driven unit tests for the status thresholds (39/40/71/72 with max 80) and clamping.
- Validation `ACCEPTED` increments once; `DUPLICATE` / `REJECTED` do not; same request twice
  increments once.
- Manual adjustment by STAFF changes status; PASSENGER → 403.

## Evidence To Retain

As in spec 003, with `Issue #33` / `Fixes #33`.

## Risks And Mitigations

| Risk | Mitigation |
|---|---|
| Counter drifts from validations | Recompute function from `ticket_validations` used in tests to cross-check |

## Exit Criteria

Occupancy tests pass in CI; PR approved by a human; AI log recorded.

## Approval

Approved by João Canais on 2026-12-03: all proposed decisions accepted as recommended.
