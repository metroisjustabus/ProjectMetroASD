# Tasks

Branch: `feature/M3-webapp-staff-disruptions` (from `feature/M3-core-delay-events`) · Issue #82

- [x] **T1 - API client** `disruptions.js` + tests (SD-04, SD-06).
- [x] **T2 - Page and navigation** — picker, trip state, staff tabs (SD-01…SD-03, SD-07).
- [x] **T3 - Action forms** — delay, cancel, divert, resolve, resume (SD-04, SD-05, SD-06).
- [x] **T4 - Tests** — Vitest + Testing Library (SD-08); lint and build.
- [x] **T5 - Manual check** — Chrome on the local HTTPS stack: delay, cancel, resolve, resume, divert; Live Tracking shows each change; screenshots.
- [x] **T6 - Docs and AI log**.

## Evidence (2026-12-09)

- T1–T4: `web/src/api/disruptions.js`, `pages/staff/StaffDisruptions.jsx`, route `#/staff/disruptions`
  (`routes.js` `staffPageOf`), nav and footer links. `StaffDisruptions.test.jsx` (6 tests): link and
  trip view; delay with `X-CSRF-Token` and reload; diversion body (other lines only, omitted stops);
  active cancellation → only Resolve → Resume; kept outcome → no action; 409 message and 403 access
  message. Web: lint, 115 tests and build green.
- T5: Chrome (Playwright, local HTTPS stack, staff account) on L1 OUT 09:30: Delay 7 → Live
  Tracking `DELAYED` with the new estimate; Cancel → `CANCELLED`; Resolve (can resume); Resume with
  12 → `DELAYED` 12 min; L1 OUT 10:00 diverted to L2 with Açude not served → `DIVERTED`, 1 stop not
  served. Notification consumed TripDelayed, TripCancelled, DisruptionResolved and TripDiverted.
  Screenshots in `evidence/`.
- Deviation from the design: staff navigation uses two nav links ("Staff inspection",
  "Disruptions") instead of tabs inside the staff page; same routes.
- T6: LOG-079.

## Review of PR #101 (2026-12-10)

- [x] **T7 - One change at a time** (SD-09) — only the submit button was disabled while saving. Now the
  other actions and the selectors are too, and they come back after success or error (new test).

## Completion Criteria

All tasks checked; `npm run lint`, `npm test`, `npm run build` green; PR to `develop` with `Closes #82`.

## Approval

Approved by João Canais on 2026-12-09 ("Aprovo as 4").
