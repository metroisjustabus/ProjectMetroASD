# Tasks - Centralized Logs & Observability

Branch: `feature/M3-observability` · Issue #30 · Owner Rodrigo Rodrigues

## Task Checklist

- [ ] **T1 - Core Observability** (OB-01, OB-02, OB-03)
  - Add `slog` initialization.
  - Add `RequestID` and `Logger` middleware.
  - Update `/health` to ping DB.
  - Validation: `go test -race ./...`, run locally, check logs for JSON and `request_id`.

- [ ] **T2 - Ticketing Observability** (OB-01, OB-02, OB-03)
  - Add the same middleware.
  - Ensure `/health` pings DB.
  - Validation: `go test -race ./...`, run locally.

- [ ] **T3 - Notification Observability** (OB-01, OB-02)
  - Add middleware.
  - Validation: `go test -race ./...`.

- [ ] **T4 - Documentation** (OB-04)
  - Add an "Observability" section to `docs/architecture.md`.

- [ ] **T5 - AI Log entry**
  - Add to `docs/AI_LOGS.md`.

## Approval

Awaiting approver (not the code writer). See `plan.md` D1-D4 and `AGENTS.md` §7.