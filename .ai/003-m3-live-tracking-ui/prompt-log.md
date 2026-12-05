# Prompt Log — 003-m3-live-tracking-ui (FR5 & FR16)

Agent Rule: Always log every prompt executed for feature `003-m3-live-tracking-ui` (`FR5`, `FR16`) inside `.ai/003-m3-live-tracking-ui/prompt-log.md` before completing each task.

## Entry Template

```markdown
### [YYYY-MM-DD HH:MM UTC] — Task T#
- **Prompt:** "<exact or verbatim user prompt>"
- **Summary of Action:** <brief description of what was implemented>
- **Files Modified:** `<file1>`, `<file2>`
```

---

### [2026-12-03 20:06 UTC] — Task T1
- **Prompt:** "Execute only task 1 from tasks.md" (clarified with: "1. .status should indeed follow what is in agagents.md and 2. The path is .ai/003-m3-live-tracking-ui/prompt-log.md")
- **Summary of Action:** Initialized `.ai/003-m3-live-tracking-ui/prompt-log.md` with header, agent logging rule, entry template, and T1 prompt entry; checked off T1 in `tasks.md`; aligned `.status` to the `AGENTS.md` single-line SDD state (`implementation:in-progress`); added `LOG-020` to `docs/AI_LOGS.md`.
- **Files Modified:** `.ai/003-m3-live-tracking-ui/prompt-log.md`, `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md`, `.ai/sdd/specs/003-m3-live-tracking-ui/.status`, `docs/AI_LOGS.md`

### [2026-12-03 20:22 UTC] — Task T2
- **Prompt:** "Proceed under implementation:in-progress. Execute Task T2 from tasks.md following design.md and AGENTS.md. Run the relevant tests/linters after implementing, update tasks.md, and log this prompt in .ai/003-m3-live-tracking-ui/prompt-log.md."
- **Summary of Action:** Implemented configurable capacity status calculation (`LOW`, `MEDIUM`, `FULL`, `UNAVAILABLE`) with `OCCUPANCY_MEDIUM_THRESHOLD` (default `50`) and `OCCUPANCY_FULL_THRESHOLD` (default `90`), validation, and zero-capacity guard in `services/ticketing/internal/domain/occupancy.go`; added boundary and environment configuration unit tests in `services/ticketing/internal/domain/occupancy_test.go`; verified `gofmt`, `go vet ./...`, and `go test -v ./...` pass; checked off T2 in `tasks.md` and recorded `LOG-021` in `docs/AI_LOGS.md`.
- **Files Modified:** `services/ticketing/internal/domain/occupancy.go`, `services/ticketing/internal/domain/occupancy_test.go`, `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md`, `.ai/003-m3-live-tracking-ui/prompt-log.md`, `docs/AI_LOGS.md`

### [2026-12-03 20:42 UTC] — Task T3
- **Prompt:** "Proceed under implementation:in-progress. Execute only Task T3 from .ai/sdd/specs/003-m3-live-tracking-ui/tasks.md following design.md and AGENTS.md. Run the relevant tests and linters after implementing, check off T3 in tasks.md, update docs/AI_LOGS.md, and append the T3 entry at the very end of .ai/003-m3-live-tracking-ui/prompt-log.md without altering previous entries. Do not commit."
- **Summary of Action:** Added `github.com/gin-gonic/gin v1.10.0` to `services/ticketing/go.mod`, created `OccupancyReader` and `MemoryOccupancyStore` in `services/ticketing/internal/store/occupancy.go`, implemented `GET /api/occupancy/:tripInstanceId` and `GET /health` in `services/ticketing/internal/api/occupancy.go` and `router.go` returning `currentOccupancy`, `maxCapacity`, `occupancyPercentage`, and `capacityStatus` (`404` when missing), wired `services/ticketing/main.go` with `slog` structured logging and env-configured thresholds, added store and HTTP handler tests, verified `gofmt`, `go vet ./...`, and `go test -v -race ./...`, checked off T3 in `tasks.md`, and logged `LOG-022` in `docs/AI_LOGS.md`.
- **Files Modified:** `services/ticketing/go.mod`, `services/ticketing/go.sum`, `services/ticketing/main.go`, `services/ticketing/internal/store/occupancy.go`, `services/ticketing/internal/store/occupancy_test.go`, `services/ticketing/internal/api/occupancy.go`, `services/ticketing/internal/api/router.go`, `services/ticketing/internal/api/occupancy_test.go`, `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md`, `docs/AI_LOGS.md`, `.ai/003-m3-live-tracking-ui/prompt-log.md`

### [2026-12-05 22:07 UTC] — Task T4
- **Prompt:** "Proceed under implementation:in-progress. Execute only Task T4 from .ai/sdd/specs/003-m3-live-tracking-ui/tasks.md following design.md and AGENTS.md. Run the relevant tests and linters after implementing, check off T4 in tasks.md, update docs/AI_LOGS.md, and append the T4 entry at the very end of .ai/003-m3-live-tracking-ui/prompt-log.md without altering previous entries. Do not commit."
- **Summary of Action:** Implemented trip disruption projection logic (`ON_TIME`, `DELAYED`, `CANCELLED`, `DIVERTED`, UTC normalization, delay offset and per-stop override, cancellation marking, diversion `NOT_SERVED` / `DIVERTED_FROM_LINE` / `divertedToLine`, scope matching, `RESOLVED` filtering, and precedence) in `services/core/internal/domain/trip_projection.go`, wrote unit tests for all 4 trip states and precedence in `services/core/internal/domain/trip_projection_test.go`, verified `gofmt`, `go vet ./...`, and `go test -v -race ./...` in `services/core`, checked off T4 in `tasks.md`, and added `LOG-023` to `docs/AI_LOGS.md`.
- **Files Modified:** `services/core/internal/domain/trip_projection.go`, `services/core/internal/domain/trip_projection_test.go`, `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md`, `docs/AI_LOGS.md`, `.ai/003-m3-live-tracking-ui/prompt-log.md`

### [2026-12-05 22:16 UTC] — Task T5
- **Prompt:** "Proceed under implementation:in-progress. Execute only Task T5 from .ai/sdd/specs/003-m3-live-tracking-ui/tasks.md following design.md and AGENTS.md. Run the relevant tests and linters after implementing, check off T5 in tasks.md, update docs/AI_LOGS.md, and append the T5 entry at the very end of .ai/003-m3-live-tracking-ui/prompt-log.md without altering previous entries. Do not commit."
- **Summary of Action:** Implemented `TripReader` and `MemoryTripStore` in `services/core/internal/store/trip.go` with unit tests in `trip_test.go`, exposed `GET /api/trips/:tripInstanceId` and `GET /health` in `services/core/internal/api/trips.go` and `router.go` returning the projected UTC stop timeline matching `design.md` (`404` when missing, `400` when blank, `500` on unexpected store error), wired `services/core/main.go` preserving `/api/hello` and `TST-05` static/fallback routes, added endpoint contract tests in `services/core/internal/api/trips_test.go`, verified `gofmt`, `go vet ./...`, and `go test -v -race ./...` in `services/core`, checked off T5 in `tasks.md`, and logged `LOG-024` in `docs/AI_LOGS.md`.
- **Files Modified:** `services/core/internal/store/trip.go`, `services/core/internal/store/trip_test.go`, `services/core/internal/api/trips.go`, `services/core/internal/api/router.go`, `services/core/internal/api/trips_test.go`, `services/core/main.go`, `.ai/sdd/specs/003-m3-live-tracking-ui/tasks.md`, `docs/AI_LOGS.md`, `.ai/003-m3-live-tracking-ui/prompt-log.md`
