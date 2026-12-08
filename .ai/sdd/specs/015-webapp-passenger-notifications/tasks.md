# Tasks - Web App: Passenger Notifications

## Implementation Order

Branch `feature/M3-webapp-notifications`, stacked on `feature/M3-notification-fault-tolerance`
with `origin/develop` merged in (design, PR #64).

## Task Checklist

- [x] **T1 - API type** (WN-01): `type` in the response and contract + Go tests.
- [x] **T2 - Language** (WN-02): English, as MI-09 (team decision, D2); notification texts unchanged.
- [x] **T3 - Web client** (WN-05, WN-07): `api/notification.js`, Vite proxy + tests.
- [x] **T4 - Page** (WN-03, WN-04, WN-06): `Notifications.jsx`, unavailable notice, styles, font,
  tab in `App.jsx`.
- [x] **T5 - Page tests** (WN-08): notification from the API appears; empty; loading;
  unavailable + retry; not logged in.
- [x] **T6 - Checks:** Go (gofmt, vet, race) and web (lint, tests, build) locally; manual compose
  run with the page.
- [x] **T7 - Docs and evidence:** `docs/issues/62-webapp-notifications.md`, AI log LOG-038. No
  commit until asked.

## Evidence (2026-12-08, local)

- Notification: `go test -race -count=1 ./...`, `gofmt -l` empty, `go vet` (with and without
  `-tags=integration`) in `golang:1.23`.
- Web (Node 20, `npm ci`): `npm run lint` clean; `npm test` 39 passed (15 new); `npm run build` OK.
- Mutations caught: ignoring `type` (2 page tests fail), not sending the token (client test
  fails), 401 shown as unavailable (page test fails), no guard for an invalid date, no reload
  after a new token, no "Try again" after a 401 (one test each).
- Review fixes (2026-12-08): an invalid or missing `created_at` shows the raw value or a dash
  instead of crashing the app; after a 401/403 the page reloads when a new token is stored and
  offers "Try again".
- Manual: compose (RabbitMQ + Notification) + Vite dev server. Through `/notification`: subscription
  to the example line created, `TripDelayed` example published in RabbitMQ, `GET
  /api/notifications` returned it with `type: DELAY`; without a token → 401. The page itself was
  not opened in a browser by the agent.
- T2: team decided English (D2); the Portuguese-texts patch was discarded.

## Completion Criteria

All tasks checked; tests pass locally and in CI; spec moves to `implementation:done`.
