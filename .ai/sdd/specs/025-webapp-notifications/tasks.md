# Tasks — Passenger notifications in the WebApp

Branch: `feature/M3-webapp-notifications` (from `feature/M3-webapp-notification-preferences`, PR #102) · Issue #62

## Task Checklist

- [x] **T1 - Core route** (PN-01) — proxy + tests + OpenAPI.
- [x] **T2 - WebApp list** (PN-02, PN-03, PN-04) — section in Alerts, API client, styles.
- [x] **T3 - Tests** (PN-05) — list, empty, error/retry; lint, tests, build.
- [x] **T4 - End to end** (PN-05) — local stack: passenger follows L1, staff records a delay, the notice appears; screenshot.
- [x] **T5 - Docs and AI log**.

## Evidence (2026-12-09)

- T1: Core `GET /api/notification/notifications` in the passenger proxy group; `TestNotificationProxyForPassengers`
  checks it forwards to `GET /api/notifications` with the passenger subject; OpenAPI `PassengerNotification`.
  Core `gofmt`, `go vet`, `go test ./...` green.
- T2/T3: "Your notices" card at the top of Alerts; 3 new Vitest cases (list in Lisbon time, empty, error + retry
  without hiding the rest of the page). `npm run lint`, `npm test` (117 passed), `npm run build` green.
- T4: local stack with this branch merged with #100 on a throwaway local branch (not pushed). Chrome: demo
  passenger follows L1, staff records a 7 min delay on the 11:00 trip → "Trip delayed — The 11:00 trip on
  2026-12-09 is running 7 minutes late" shown in Lisbon time (`convo_log_files/2026-12-09/LOG-075-notices.png`).
  Notification stopped → the section says "Your notices are temporarily unavailable" with "Try again", the rest
  of the page stays (`LOG-075-notices-down.png`).
- Found while merging: #100 and #102 conflict in `services/core/internal/api/auth.go` (Auth struct fields),
  `contracts/openapi/core.yaml` (schemas) and `docs/AI_LOGS.md`. Both sides must be kept; whichever merges second
  needs this resolution.

## Completion Criteria

Tests green; PR to `develop` with `Closes #62` (merge after #102); AI log.

## Approval

Approved by João Canais on 2026-12-09 ("aprovo da pr").
