# Tasks

Branch: `feature/M3-webapp-notification-preferences` (from `develop`) · Issue #83

- [x] **T1 - Core proxy** + Go tests (NP-01, NP-02, NP-08); `core.yaml`; compose env.
- [x] **T2 - API client** `notification.js` + tests.
- [x] **T3 - Alerts page** (NP-03, NP-04, NP-06, NP-07) + nav.
- [x] **T4 - Follow buttons** on Lines and trip tracking (NP-05).
- [x] **T5 - Tests, lint, build** (NP-08).
- [x] **T6 - Manual check** — local stack: follow L1, set preferences, reload; stop Notification → message, rest works; screenshots.
- [x] **T7 - Docs and AI log**.

## Evidence (2026-12-09)

- T1: `services/core/internal/api/notification.go` (routes under `/api/notification`), the service
  client now serves Ticketing and Notification (`newServiceClient`, 204 forwarded, no empty
  `Idempotency-Key`); `NOTIFICATION_URL` in `main.go` and `docker-compose.local.yml`; `core.yaml`.
  `notification_test.go`: 401 guest, 403 staff, 403 without CSRF, 400 for an extra `user_id` field,
  exact forwarded method/path/body with a PASSENGER service token, 503 when Notification fails or
  has no URL. All Core tests and `go vet` green.
- T2–T5: `api/notification.js`, `auth.js` `protectedRequest` (PUT/DELETE with CSRF),
  `pages/passenger/AlertsPage.jsx`, `components/FollowButton.jsx` on Lines and trip tracking, nav
  "Alerts" and footer link. `AlertsPage.test.jsx` (5 tests). Web: lint, 114 tests and build green.
- T6: Chrome (Playwright, local HTTPS stack, demo passenger): Lines → "Follow line" → "Following
  line ✓"; Alerts lists "Line Blue Line"; Diversions unticked and saved; after a reload both are
  still there; Notification container stopped → "Alerts are temporarily unavailable…" with "Try
  again", Lines page still shown with "Alerts unavailable" in place of the button. Screenshots in
  `evidence/`.
- T7: `docs/architecture.md`, LOG-065.

## Review of PR #102 (2026-12-10)

- [x] **T8 - Line of a followed trip** (NP-03) — the trip detail answers the line **code** in `line_id`,
  and the page looked it up by UUID, so it showed "Trip". The page now uses the code; the test
  fixture used a UUID and hid the bug, so it was aligned with `core.yaml`.
- [x] **T9 - Repeated unfollow** (NP-09) — `unfollow` treats `404 not_found` as done. Tests: lost answer
  and second click on the Alerts page; already removed subscription on the Follow button.

## Completion Criteria

All tasks checked; Go and web checks green; PR to `develop` with `Closes #83`.

## Approval

Approved by João Canais on 2026-12-09 ("Aprovo as 4").
