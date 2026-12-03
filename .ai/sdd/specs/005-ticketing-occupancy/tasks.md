# Tasks - Dynamic Trip Occupancy

Branch: `feature/M3-ticketing-occupancy` (after spec 004) · Issue #33

## Task Checklist

- [ ] **T1 - Migration 0003** (`trip_occupancy`) (TO-01)
- [ ] **T2 - Domain `Occupancy`** (TO-01, TO-02) — thresholds 39/40/71/72/80, clamping.
- [ ] **T3 - Store** — recompute inside the validation transaction; manual adjustment (TO-03, TO-05).
- [ ] **T4 - API** — public reads, STAFF adjustment (TO-04, TO-05).
- [ ] **T5 - Tests through validations** — ACCEPTED counts once, DUPLICATE/REJECTED/replay do not.
- [ ] **T6 - Contract** — `ticketing.yaml` occupancy endpoints.

## Completion Criteria

Tests passing locally and in CI; PR with `Closes #33`; AI log; `.status` → `implementation:done`.

## Approval

Approved by João Canais on 2026-12-03 ("Aprovo as 5").
