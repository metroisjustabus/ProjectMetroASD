# Implementation Summary — `003-m3-live-tracking-ui` (FR5 & FR16)

**Feature:** Real-Time Trip Tracking (`FR5`) & Passenger Capacity Monitoring (`FR16`)  
**Repository:** `ProjectMetroASD`  
**Final SDD Status:** `implementation:done` (ready for human review / `review:done`)  
**Audit Trail:** `docs/AI_LOGS.md` (`LOG-020` – `LOG-026`) and `.ai/003-m3-live-tracking-ui/prompt-log.md` (T1–T7)

---

## Task-by-Task Breakdown

### T1 — Initialize Prompt Log & Agent Rule
* Created `.ai/003-m3-live-tracking-ui/prompt-log.md` with the header, mandatory agent logging rule, entry template, and T1 record.
* Aligned `.ai/sdd/specs/003-m3-live-tracking-ui/.status` to the single-line SDD lifecycle format (`implementation:in-progress`) defined in `AGENTS.md`.
* Checked off T1 in `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md` and recorded `LOG-020` in `docs/AI_LOGS.md`.

### T2 — Configurable Capacity Status Calculator (`FR16`, `AM-07`)
* **Domain Logic (`services/ticketing/internal/domain/occupancy.go`):**
  * Implemented `CapacityStatus` (`LOW`, `MEDIUM`, `FULL`, `UNAVAILABLE`) and `OccupancyThresholds` with defaults `50%` (medium) and `90%` (full).
  * Added `LoadOccupancyThresholdsFromEnv()` to read and validate `OCCUPANCY_MEDIUM_THRESHOLD` and `OCCUPANCY_FULL_THRESHOLD` (`0 <= medium < full <= 100`).
  * Implemented `CalculateOccupancy()` and `CalculateCapacityStatus()` using exact integer cross-multiplication, clamping negative occupancy to `0`, and guarding `maxCapacity <= 0` by returning `UNAVAILABLE` (`0%`).
* **Unit Tests (`services/ticketing/internal/domain/occupancy_test.go`):**
  * Covered boundary percentages (`0%`, `49%`, `49.5%`, `50%`, `89%`, `89.5%`, `90%`, `92%`, `100%`, `>100%`), zero/negative capacity guards, negative occupancy clamping, and environment variable parsing.
* Logged `LOG-021` in `docs/AI_LOGS.md`.

### T3 — Expose `GET /api/occupancy/{tripInstanceId}` Endpoint (`FR16`, `IN-02`, `NFR7`)
* **Dependencies (`services/ticketing/go.mod`, `go.sum`):** Added `github.com/gin-gonic/gin v1.10.0`.
* **Store Layer (`services/ticketing/internal/store/occupancy.go`, `occupancy_test.go`):** Implemented `OccupancyReader`, `ErrTripOccupancyNotFound`, `TripOccupancy`, and a thread-safe `MemoryOccupancyStore` with unit tests.
* **API & Entrypoint (`services/ticketing/internal/api/occupancy.go`, `router.go`, `occupancy_test.go`, `main.go`):**
  * Wired public `GET /api/occupancy/:tripInstanceId` returning `tripInstanceId`, `currentOccupancy`, `maxCapacity`, `occupancyPercentage`, and `capacityStatus` (`404` when missing, `400` when blank, `500` on store failure).
  * Wired `GET /health` (`NFR7`) and structured JSON `slog` logging.
  * Added HTTP handler and router tests.
* Logged `LOG-022` in `docs/AI_LOGS.md`.

### T4 — Trip Disruption Projection Logic (`FR5`, `FR6`–`FR8`, `AM-09`–`AM-11`, `MI-04`, `MI-09`)
* **Domain Logic (`services/core/internal/domain/trip_projection.go`):**
  * Implemented `ProjectTrip` and supporting domain types (`TripStatus`, `StopStatus`, `DisruptionType`, `DisruptionScope`, `DisruptionState`, `ProjectedTrip`, `ProjectedStop`, etc.).
  * Handled all four trip states: `ON_TIME`, `DELAYED` (constant delay offset to remaining stops and per-stop overrides), `CANCELLED` (subsequent stops marked `CANCELLED`), and `DIVERTED` (skipped stops marked `NOT_SERVED`, replacement stops inserted as `DIVERTED_FROM_LINE` with `divertedFromLine`, and `divertedToLine` populated).
  * Enforced `RESOLVED` disruption filtering, scope matching (`TRIP`, `LINE`, `STOP`, `PERIOD`), precedence (`CANCELLATION > DIVERSION > DELAY`), and UTC timestamp normalization.
* **Unit Tests (`services/core/internal/domain/trip_projection_test.go`):**
  * Covered all four trip states and disruption precedence rules.
* Logged `LOG-023` in `docs/AI_LOGS.md`.

### T5 — Expose `GET /api/trips/{tripInstanceId}` Endpoint (`FR5`, `IN-02`, `NFR7`)
* **Store Layer (`services/core/internal/store/trip.go`, `trip_test.go`):** Implemented `TripReader`, `ErrTripNotFound`, and thread-safe `MemoryTripStore` with unit tests.
* **API & Entrypoint (`services/core/internal/api/trips.go`, `router.go`, `trips_test.go`, `services/core/main.go`):**
  * Exposed public `GET /api/trips/:tripInstanceId` returning the projected trip and stop timeline in UTC (`404`, `400`, and `500` error handling) alongside `GET /health`.
  * Updated `services/core/main.go` with structured JSON `slog` logging while preserving `/api/hello` and `TST-05` static/fallback routes.
  * Added endpoint contract tests for all four projected states and error responses.
* Logged `LOG-024` in `docs/AI_LOGS.md`.

### T6 — Frontend Live Tracking UI & Capacity Monitoring (`FR5`, `FR16`, `NFR1`, `NFR2`)
* **API Clients (`web/src/api/core.js`, `web/src/api/ticketing.js`):**
  * Implemented `fetchTripById` for the Core service.
  * Implemented `fetchTripOccupancy` with a strict 2-second timeout and error isolation so failures gracefully degrade to `capacityStatus: "UNAVAILABLE"`.
* **Utilities & Hooks (`web/src/utils/time.js`, `web/src/hooks/useTripTracking.js`):**
  * Added UTC-to-`Europe/Lisbon` time formatting (handling DST).
  * Implemented `useTripTracking` with isolated 5-second polling.
* **UI Components (`web/src/components/CapacityBadge.jsx`, `web/src/pages/passenger/TripTrackingPage.jsx`, `web/src/pages/passenger/index.js`, `web/src/App.jsx`):**
  * Built `CapacityBadge` and `TripTrackingPage` displaying live stop timelines, disruption states (`ON_TIME`, `DELAYED`, `CANCELLED`, `DIVERTED`), and `Capacity: Unavailable` fallback when Ticketing is unreachable.
* **Testing Setup (`web/package.json`, `web/vitest.config.js`, `web/src/test/setup.js`, `*.test.js(x)`):**
  * Configured Vitest + React Testing Library + `jsdom` and added 15 unit/UI tests across `time.test.js` (3), `CapacityBadge.test.jsx` (5), and `TripTrackingPage.test.jsx` (7).
* Logged `LOG-025` in `docs/AI_LOGS.md`.

### T7 — Final Verification & Status Update (`NFR8`)
* Executed full uncached test suites, linters, and builds across all affected components.
* Verified `.ai/003-m3-live-tracking-ui/prompt-log.md` contains entries T1–T7.
* Checked off T7 in `tasks.md`, transitioned `.status` from `implementation:in-progress` to `implementation:done`, and recorded `LOG-026` in `docs/AI_LOGS.md`.

---

## Verification Summary

| Component | Checks Run | Result |
| :--- | :--- | :--- |
| **`services/core`** | `gofmt -l .`, `go vet ./...`, `go test -count=1 -race ./...`, `go build ./...` | Passed |
| **`services/ticketing`** | `gofmt -l .`, `go vet ./...`, `go test -count=1 -race ./...`, `go build ./...` | Passed |
| **`web/`** | `npm run lint` (`eslint .`), `npm test` (`vitest run` — 15/15 tests), `npm run build` (`vite build`) | Passed |
| **`services/notification`** | `gofmt -l .`, `go vet ./...` *(unaffected placeholder; no `main` yet)* | Clean / Unaffected |
## PR #63 review verification

Core now loads a dated example at normal startup. The following requests used the actual service binaries.

| Request | Observed response |
|---|---|
| `GET /api/trips/4ea49409-ffbb-5ba8-a1e5-8473809e35ee` | HTTP 200. `id` matches the requested UUID, `line_id: "L3"`, `status: "ON_TIME"`, `disruption: null`, and nine ordered stops. |
| `GET /api/trips/00000000-0000-4000-8000-000000000001` | HTTP 404 with `{"error":"trip instance not found"}`. |
| `GET /api/occupancy/4ea49409-ffbb-5ba8-a1e5-8473809e35ee` | HTTP 200. `current_occupancy: 0`, `max_capacity: 80`, `remaining: 80`, `status: "LOW"`, `manual_adjustment: 0`, and `updated_at: null`. |
| `GET /api/occupancy?trip_instance_id=4ea49409-ffbb-5ba8-a1e5-8473809e35ee,00000000-0000-4000-8000-000000000001` | HTTP 200. The same canonical object shape for each UUID, in request order. |

The seed timeline on 2026-12-08 runs from Coimbra-B at 09:00 UTC through Casa do Sal, Açude, Arnado, Aeminium, Loja do Cidadão, Câmara and Mercado to República at 09:16 UTC, in two-minute increments. Chromium verified all nine stops with Ticketing running and verified that the timeline remained visible with “Capacity: Unavailable” after stopping Ticketing.

The branch uses an in-memory sample. The separate Core SQLite branch supplies a dated trip catalogue but its seed has no populated `stop_schedules` or persisted active-disruption feed for this projection. PR #56 and PR #63 both register the trip detail route, so the integration needs one handler backed by the SQLite data. The verified sample uses the approved stop offsets until that integration is available.
