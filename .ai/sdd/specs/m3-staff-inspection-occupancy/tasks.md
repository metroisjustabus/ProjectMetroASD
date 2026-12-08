# Implementation Checklist — Task 18

Execute in order after human approval of the tasks. Mark each item complete after verification. Follow AGENTS.md for state transitions and record AI-assisted work in `docs/AI_LOGS.md`.

## Prompt logging

For every human prompt about Task 18, including reviews, decisions, corrections and implementation requests, append one entry to prompt-log.md in this directory before finishing the turn. Record the UTC timestamp, task or phase, exact human prompt and a brief outcome. Preserve the prompt’s wording and line breaks. Append new entries in chronological order and preserve existing entries. If a prompt explicitly prohibits all file edits, defer its entry until the next authorised write. Continue using docs/AI_LOGS.md for the project’s AI activity summaries.

- [x] **T1 — Confirm integration.** Verify the current contracts, Staff entry point and the approved definitions of active validation and occupancy refresh. Identify representative responses for both inspection filters.
- [x] **T2 — Protect Staff access (S18-01).** Integrate the session, navigation and direct entry. Test STAFF, PASSENGER, missing and expired sessions. Check that unauthorised states issue no history request and that 401/403 clears protected results.
- [x] **T3 — Implement inspection (S18-02/03/05).** Query with exactly one filter. Show ticket usage, history and the approved inspection view. Test both filter modes, each validation outcome, empty input, clearing and empty history.
- [x] **T4 — Show occupancy for the selected trip (S18-04/06).** Use the merged Ticketing client and the single-trip endpoint described in design.md. In trip mode, load on selection. In ticket mode, require explicit selection of a dated trip. Display current count, maximum, remaining places and the observation time in Lisbon. Test the initial read, a changed reading after five seconds, a recorded zero, and a successful response without an observation. Verify that clearing the selection, changing trips, leaving the page or losing Staff access stops the old refresh and prevents stale results.
- [x] **T5 — Verify failure handling and layout (S18-05/07/08).** Delay trip A until after trip B, simulate timeout and 503, and verify recovery on retry. Exercise both directions of panel failure: history remains usable during an occupancy outage, and an inspection service failure leaves valid occupancy available while Staff access is valid. Confirm 401/403 on protected history clears protected content. Check keyboard navigation, English labels, Lisbon times and desktop/mobile layouts.
- [x] **T6 — Verify the delivery.** Run `npm run lint`, `npm test` and `npm run build` in `web/`. Against running services, check Staff navigation and direct entry, a Staff history query, passenger refusal on protected history, and occupancy for the selected trip. Smoke-test the passenger tracking route and capacity fallback after the shared-client changes. Record the commands, results and any limitations for the PR. Update the AI log and SDD state per AGENTS.md.

For each completed task, append its verification before Completion Evidence. Record which checks used mocks and which exercised running services.

## T1 Verification (FR14, FR15)

Reviewed branch `feature/M3-back-office-inspection-occupation` at `dd80236` (also local `develop`), using the prior review in [prompt log entry 1](prompt-log.md) as the baseline.

- **Staff entry point.** `web/src/App.jsx` is the integration point. Its navigation uses React state and currently has no Staff link or direct route. `web/src/pages/staff/index.js` is a placeholder. `web/src/auth.js` exposes `getSession()` with the role and numeric expiry check. `web/src/api/ticketing.js` provides bearer auth, a five-second request timeout and error handling. The two read methods and protected navigation are future implementation work.
- **History.** `contracts/openapi/ticketing.yaml`, `internal/api/router.go` and `internal/api/validations.go` in Ticketing agree on bearer authentication, STAFF access and exactly one non-empty filter. The store orders history by timestamp descending and preserves all outcomes. The accepted view filters by ACCEPTED for the selected dated trip.
- **Occupancy.** The single-trip endpoint is public at the service. Missing data returns zero, default capacity and `updated_at: null`. A stored zero has a non-null timestamp. The service computes the count from accepted validations and the manual adjustment, clamped to capacity. The approved five-second panel refresh is separate from the HTTP request timeout.
- **Response fields.** History also returns `reason` and `trip_full`. Occupancy also returns `status` and `manual_adjustment`. These fields are part of the wire contract. The approved design specifies the displayed fields.
- **Tests.** `go test ./internal/api ./internal/store` passed from `services/ticketing`.

| Request | Representative response and evidence |
|---|---|
| History by `ticket_id` | HTTP 200 array. `internal/api/validations_test.go` seeds ACCEPTED and DUPLICATE rows for one ticket on `trip-1`. The store fixture places the later `trip-2` row first. |
| History by `trip_instance_id` | HTTP 200 array. `TestListValidationsAndKnownTrips` in `internal/store/validations_test.go` seeds one ticket across two trips and returns only its `trip-1` row for that filter. Empty history is `[]`. |
| Observed occupancy | The `TestOccupancyEndpoints` fixture reaches 72/80 after one accepted validation and a +71 adjustment. A single-trip reading for that state has `remaining: 8`, `status: "FULL"`, `manual_adjustment: 71` and a UTC `updated_at`. An observed zero also has a UTC timestamp. |
| No occupancy data | The first public GET in `TestOccupancyEndpoints` returns the default response. For `trip-1` that is zero passengers, capacity and remaining both 80, `status: "LOW"`, `manual_adjustment: 0` and `updated_at: null`. |

## T2 Verification (S18-01, S18-07)

- `/#/staff/inspection` opens directly or through the Staff-only navigation link. The fragment works with the existing static app entry point.
- Web tests cover STAFF, PASSENGER, missing and expired sessions, expiry while the page is open, and zero outbound requests from blocked direct entries. Access-boundary tests inject Ticketing 401/403 errors and verify that the protected results unmount and the appropriate message appears. The history query itself belongs to T3.
- Ticketing HTTP tests verify history returns 200 for STAFF, 403 for PASSENGER and 401 for missing or expired sessions.
- All 32 WebApp tests, lint, build and the Ticketing API suite passed. Node 26 needed `NODE_OPTIONS=--no-experimental-webstorage` for Vitest to use jsdom storage.

## T3 Verification (FR14, S18-02/03/05)

- The Staff inspection route sends one encoded, authenticated filter per search. Ticket history uses the API order and displays the dated trip, Europe/Lisbon time, outcome, and available usage fields.
- Trip inspection shows the accepted subset for the selected trip and retains all outcomes in history. Empty identifiers, loading, clear, and empty history have explicit behavior.
- Six route-level tests cover ticket and trip query encoding, all outcomes, Lisbon summer time, unlimited and zero journeys, blank searches, clearing, empty history, stale responses, and the 401/403 gate. The suite uses mocked Ticketing responses.
- `NODE_OPTIONS=--no-experimental-webstorage npm test` (38 tests), `npm run lint` and `npm run build` passed.

## T4 Verification (FR15, S18-04/06)

- Trip search selects a dated trip for occupancy. Ticket search shows a separate selector populated from the history and waits for explicit selection.
- The panel uses the shared public Ticketing read and displays the observation in Lisbon time. It refreshes every five seconds without repeating the history query and cancels pending requests when the selection or access changes.
- Seven route-level tests using mocked Ticketing responses cover the initial read, changed reading after five seconds, recorded zero, missing observation, explicit selection and clearing, changing trips, leaving the page, and access loss.
- `NODE_OPTIONS=--no-experimental-webstorage npm test` (62 tests), `npm run lint` and `npm run build` passed. Live service verification is tracked in T6.

## T5 Verification (FR14, FR15, S18-05/07/08)

- Five added WebApp tests used mocked Ticketing responses to verify that late history and occupancy responses for trip A cannot replace trip B, occupancy timeout retains history and labels the last observation, a history 503 leaves valid occupancy visible, and both panels recover on retry. History 401/403 clears both panels and aborts occupancy polling.
- Headless Chromium exercised the production build at 1280, 375 and 320 px with mocked Ticketing responses. Tab, Arrow Down and Enter supported search and clear. The Staff controls and results displayed English labels and converted 08:03 UTC to 09:03 in Lisbon. The page and result panels had no horizontal overflow at those widths.
- `NODE_OPTIONS=--no-experimental-webstorage npm test` (67 tests), `npm run lint`, `npm run build` and `git diff --check` passed. Live service verification is tracked in T6.

## T6 Verification (FR14, FR15, NFR1, NFR8)

- From `web/`, `npm run lint`, `NODE_OPTIONS=--no-experimental-webstorage npm test` (67 tests), and `npm run build` passed. The WebApp suite uses mocked responses.
- Built Core and Ticketing with `go build`, started both binaries through their normal entry points, and served the production build with Vite preview proxying to the local services. Ticketing used a temporary SQLite database and locally signed test JWTs. No service responses were mocked in the live check.
- For Core’s seeded L3 trip `4ea49409-ffbb-5ba8-a1e5-8473809e35ee`, a passenger purchase and Staff validation each returned 201, with the validation marked ACCEPTED. `GET /api/validations?trip_instance_id=…` returned 200 with that record for Staff and 403 for the passenger. The public occupancy GET returned 200 with 1 passenger, capacity 80, 79 remaining places and a non-null observation time.
- Chromium opened Staff inspection from the navigation and direct URL, displayed the accepted record and occupancy, and blocked passenger direct entry before a history fetch. The passenger tracking route displayed the nine-stop L3 timeline and live capacity. After stopping Ticketing, the timeline stayed visible and the badge changed to “Capacity: Unavailable.”
- Confirmed [issue #25](https://github.com/metroisjustabus/ProjectMetroASD/issues/25) for Task 18 using `gh issue view 25`. Set the SDD state to `implementation:done`. The PR, CI status, and Task Plan update remain pending in the delivery checklist.

## Completion Evidence

- [ ] PR into `develop` linked to the issue for Task 18. Confirm the issue number on GitHub.
- [ ] Validation results recorded and CI green.
- [ ] Task 18 status updated in the Task Plan.

Record actual links and results as they become available. Follow the project permissions for publishing the PR and updating the Task Plan.
