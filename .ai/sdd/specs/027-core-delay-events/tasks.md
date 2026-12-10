# Tasks

Branch: `feature/M3-core-delay-events` (from `develop`) · Issue #81

- [x] **T1 - Store `RecordTripDelay` + history with DELAY** (DE-02…DE-05, DE-08)
  - Validation: store tests — recalculation from the chosen occurrence, replay, new value closes the
    previous record, 0 → NORMAL, 409 on cancelled/diverted trip, invalid occurrence/minutes keep state.
- [x] **T2 - API route** (DE-01) — validation: 401 guest, 403 passenger, 403 bad CSRF, 400, 404, 201, 200 replay.
- [x] **T3 - Event publishing** (DE-06, DE-07) — fake publisher: one envelope per operation, payloads
  validate against `contracts/events` examples' schema; failing publisher still answers 201.
- [x] **T4 - Wiring + OpenAPI** — `main.go`, `core.yaml`; Core integration test (tag `integration`)
  publishes a real `TripDelayed` to RabbitMQ in CI.
- [x] **T5 - Manual check** — local stack: staff delay on L1 OUT 08:30 → trip tracking shows the new
  estimates; Notification logs the consumed event; stop RabbitMQ → delay still 201.
- [x] **T6 - Docs and AI log** — `docs/architecture.md` (Core now publishes), seed-demo L1 08:30 delay, LOG entry.

## Evidence (2026-12-09)

- T1: `internal/store/delays_test.go` — 08:20/08:30 + 6 → 08:26/08:36, earlier stops and another trip
  unchanged; replay returns the same record; 3 min closes the 6 min record; 0 → NORMAL and planned
  times; rejected input (no minutes, −1, no description, other trip's occurrence, unknown trip) leaves
  the trip as it was; 409 on a cancelled trip; history lists both DELAY records as RESOLVED.
- T2/T3: `internal/api/delays_test.go` — 401 guest, 403 passenger, 403 without CSRF, 400, 404, 201,
  200 replay without event; TripDelayed / TripCancelled / TripDiverted (`skipped_stop_ids` = stop ids
  of the omitted occurrences) / DisruptionResolved payloads; failing publisher still answers 201.
- T4: `internal/api/delays_integration_test.go` (tag `integration`) receives the TripDelayed of a
  staff delay from a real RabbitMQ 4.1; all Core tests also pass with `-race`.
- T5: local HTTPS stack, `deploy/seed-demo.py` twice: L1 OUT 08:30 delayed 10 min, Core logs
  `event published TripDelayed`, Notification logs `event processed` (0 subscribers yet); the second
  run publishes nothing (replay). RabbitMQ stopped: delay 12 min answered in 3 ms, estimates moved to
  08:42 and the Core logged `event not published … no such host`; RabbitMQ started again: the next
  delay was published.
- T6: `docs/architecture.md` (event flow row), `docs/authentication.md` and `deploy/seed-demo.py`
  (L1 08:30 delay of docs/seed/02), LOG-078.

## Review of PR #100 (2026-12-10)

Rafasta236 asked for two checks; both are now covered by tests.

- [x] **T7 - Delay left ACTIVE after a resume without delay** (DE-10) — confirmed and fixed in
  `ResumeDisruption`. `TestResumeWithoutDelayClosesThePreviousDelay` (store, with and without delay)
  and `TestResumeWithoutDelayPublishesTheDelayResolution` (API event).
- [x] **T8 - Schedule version in `EventFacts`** (DE-11) — reads `instance_templates` when PR #99 is
  integrated and the template otherwise, so the two PRs can be merged in any order.
  `TestEventFactsUseTheScheduleVersionOfTheInstance`.

## Completion Criteria

All tasks checked; `gofmt`, `go vet`, `go test` (and integration in CI) green; PR to `develop` with `Closes #81`.

## Approval

Approved by João Canais on 2026-12-09 ("Aprovo as 4").
