# Tasks

Branch: `feature/M3-webapp-planner-occupancy` (from `develop`) · Issue #84

- [x] **T1 - Compact badge** + test (PO-01).
- [x] **T2 - Planner rows read occupancy** (PO-01…PO-04) + tests (PO-05).
- [x] **T3 - Manual check** — local stack: L1 08:00 (25) Low, L3 18:00 (75) Full; one validation raises a row; Ticketing stopped → Unavailable; screenshots.
- [x] **T4 - Docs and AI log**.

## Evidence (2026-12-09)

- T1: `CapacityBadge` `compact` prop (label and segments, no metrics); test in `CapacityBadge.test.jsx`.
- T2: `TripFinder.jsx` `DepartureOption` reads `fetchTripOccupancy(trip_instance_id)` with the row's
  abort signal; new test in `TripFinder.test.jsx`: Low / Medium / Unavailable per row, metrics
  hidden, duration still shown when Ticketing fails, only the rows on screen are read and "Show
  more" reads the next one. Web: lint, 111 tests and build green.
- T3: Chrome (Playwright, local HTTPS stack), Coimbra-B → Lousã - Estação from 08:25:
  L1 09:00 set to 39/80 (Low); one accepted validation of a demo-passenger ticket through the
  Ticketing API → 40/80; the planner row changed from "Low Occupancy" to "Medium Occupancy" and Live
  Tracking showed "Medium Occupancy (40/80 · 50%)" (PO-02). Ticketing stopped → every row
  "Capacity: Unavailable", times and durations still shown (PO-03). Screenshots in `evidence/`.
- T4: LOG-081.

## Completion Criteria

All tasks checked; lint, tests and build green; PR to `develop` with `Closes #84`.

## Approval

Approved by João Canais on 2026-12-09 ("Aprovo as 4").
