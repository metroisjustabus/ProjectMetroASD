# Tasks - WebApp shell from the design and HTTPS for login

## Task Checklist

- [x] **T1 - HTTPS proxy in the local stack** (SH-01, SH-03)
  - `deploy/Caddyfile`, `https` service and Core auth env in `docker-compose.local.yml`; `.env.example`.
  - Validation: compose up; sign up, sign in, buy and see the ticket in the wallet on `https://localhost:8443`; `/health` on 5000.
- [x] **T2 - HTTPS in the dev compose and CD** (SH-02)
  - Same proxy in `docker-compose.dev.yml`; `cd.yml` passes `PUBLIC_HOST`, `JWT_SECRET`, `AUTH_STAFF_*`.
  - Validation: `docker compose config` with dummy values; CI green.
- [x] **T3 - Navbar from the design** (SH-04)
  - Validation: tests for links, current page, Staff link only for STAFF, mobile menu toggle.
- [x] **T4 - Home hero and footer** (SH-05, SH-06)
  - Validation: tests for hero, tracking form opens `/trips/:id`; placeholder removed.
- [x] **T5 - Ticket card style** (SH-07)
  - Validation: existing TicketStore tests pass.
- [x] **T6 - Run and record** (SH-08)
  - lint, tests, build, Go tests; run the stack and check in the browser; `docs/authentication.md`; AI_LOGS entry.

- [x] **T7 - Role-aware navigation** (SH-09)
  - Validation: tests for guest, passenger and staff menus and for leaving a protected page on sign-out.
- [x] **T8 - Hero with the trip search** (SH-12)
  - Validation: existing TripFinder tests pass inside the hero.
- [x] **T9 - Lines page** (SH-10)
  - Validation: tests with mocked API (tabs, stops, interchanges, zones, inactive line, error/loading states).
- [x] **T10 - Map page** (SH-11)
  - Validation: tests that every API stop of an active line is drawn and labelled; screenshot check.
- [x] **T11 - Run, record and commit** - lint, tests, build, Chrome screenshots, AI log.

- [x] **T12 - Planner layout for the trip search** (SH-13)
  - Validation: App tests for search, swap, results and return with the query kept.
- [x] **T13 - Home sections** (SH-14)
  - Validation: tests for each section with mocked API, roles on the fares buttons, error states.

- [x] **T14 - Planner shows trips at once** (SH-15)
  - Validation: `TripFinder.test.jsx` (default route and next trips, swap, empty date, next day
    automatic and manual); 100 WebApp tests, lint and build pass; checked in Chrome at 23:30, when
    the opening search moved to Wednesday 9 December.

- [x] **T15 - "Leave at" filter** (SH-16)
  - Validation: `TripFinder.test.jsx` (prefilled time on another date, earlier time today, no trip
    after the time, next day clears it) and App test for the prefilled value; 102 WebApp tests, lint and build pass; Chrome: Coimbra-B → Serpins from 17:40 lists 18:00 → 19:17; from 08:10, 08:30 → 09:38 first.

## Evidence (2026-12-08)

- T1: stack up with `deploy/docker-compose.local.yml`; on `https://localhost:8443` signup 200, login 200
  with the `__Host-metro_session` cookie marked Secure, the same purchase sent twice with one
  `Idempotency-Key` returned the same ticket and the wallet listed 1 ticket; Staff test login 200 and
  validation history 200. Over plain HTTP the login is refused (403) and `/api/lines` answers 200 (SH-03).
- T2: `docker compose config` passes for the dev file; `caddy validate` passes for the Caddyfile. The
  VM deploy waits for the `PUBLIC_HOST` variable and the secrets in the `development` environment.
- T3–T5: Chrome screenshots at 1280 px and 390 px of home, tickets and wallet (signed in through the
  UI); the bus animation runs; the mobile menu opens.
- Sign-in opened over `http://` failed with "security token has expired" (the Core rejects the
  `http://` origin). The sign-in page now says that HTTPS is needed and links to
  `https://<host>:8443`; checked in Chrome on both addresses.
- T6: `npm run lint` clean, 76 WebApp tests and `npm run build` pass. No Go code changed.

- T7–T11 (2026-12-08, after PRs #74, #75 and #76 were merged): guests see Home, Lines, Map and
  Network; a PASSENGER also sees Tickets, Wallet and "Buy ticket"; STAFF sees Staff inspection.
  Ending the session on a passenger page returns to Home. The hero card holds the trip search of
  PR #76. Lines and Map read `/api/lines`, `/api/lines/{id}/stops` and `/api/trips`; per-stop minutes
  were left out by decision of the member (not in the API or data model). The Network page test
  now looks for its own "Lines" button inside the page content. Lint, 90 WebApp tests and build
  pass; checked in Chrome on `https://localhost:8443`.

- T12–T13: trip search as the design planner (From ⇅ To, Date + Search, results as rows that open
  the tracking; the fields and the last search are kept on return). Home sections: line status
  ribbon from today's trips, lines at a glance, how it works, fares by role. The Network NFR1 test
  now ignores the home's public fares request. Labels were moved out of the selects after Chrome
  read the options as part of the field name. Lint, 95 WebApp tests and build pass; full home
  checked in Chrome.

- T4/T12 (2026-12-11): compacted the home hero and planner at the member's request so the
  animated bus is visible on opening the page without scrolling. On short desktop viewports
  the illustration sits under the headline; the mobile stacking, original artwork, all controls,
  departure expansion and reduced-motion preference are retained. Layout regression tests
  (`e2e/tests/home-layout.spec.ts`) passed in Chromium against Vite with mocked API data
  at 1909 × 953, 1366 × 768 and 390 × 844; lint, 188 WebApp tests and build passed.

- T4/T12 follow-up (2026-12-11): the header height is measured as it changes with roles, font
  and viewport, so the hero fills the first desktop viewport and the line status ribbon begins
  below it. Three initial departures remain visible and the results can expand. Browser regression
  checks passed at 1909 × 953, 1440 × 900, 1366 × 768 and for the public home; mobile stacking
  retained. Real local Staff preview verified with the line ribbon starting at y=953.

## Completion Criteria

- All tasks checked, tests passing (NFR8), entry in `docs/AI_LOGS.md`, `.status` updated.
