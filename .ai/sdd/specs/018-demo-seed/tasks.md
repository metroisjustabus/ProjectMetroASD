# Tasks

- [x] **T1 - Seed stop occurrences in Core** (DS-01…DS-04)
  - Validation: store tests for the minutes of L1/L2/L3 both directions, UTC conversion, idempotency and preserved delays.
- [x] **T2 - Demo script** (DS-05…DS-07)
  - Validation: run twice against the local HTTPS stack; trip search, tracking, occupancy and wallet show the data.
- [x] **T3 - Docs and AI log** (`docs/authentication.md` run section, LOG-060).

## Evidence

- T1: `stop_schedule_seed_test.go` (minutes per line and direction, Lisbon summer time, idempotency
  with a preserved delay); all Core Go tests and `go vet` pass (golang:1.23 container).
- T2: run for 2026-12-08 and 2026-12-09, then 5 more times with the same result. The L1 08:30
  occupancy is skipped on holidays (hourly timetable). Chrome: search República → Lousã - Estação
  lists 07:00, 07:30…; the 09:00 L2 shows "Trip cancelled"; the ribbon shows "1 trip cancelled".
  The Caddyfile now routes the public `/ticketing/api/occupancy` reads (found during this check).
- T3: `docs/authentication.md` "Demo data" section, LOG-060.

## Completion Criteria

All tasks checked, Core tests and lint green, script run twice with the same result.
