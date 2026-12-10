# Design — Passenger notifications in the WebApp

- Core `internal/api/notification.go`: add `GET /notifications` to the `/notification` group
  (passenger only, no body, forwarded as `GET /api/notifications` with the service token; 503
  `notification_unavailable` on failure). OpenAPI `core.yaml`: path + `Notification` schema.
- Web `api/notification.js`: `listNotifications()`.
- Web `pages/passenger/AlertsPage.jsx`: new `Notices` section first ("Your notices"), each item a
  card with the title, message and `formatDateTime` (Lisbon); status text "New" for PENDING/SENT
  is not needed (out of scope). Uses existing `.alerts-*` styles plus a list style.
- Tests: `notification_test.go` (route forwarded, staff 403), `AlertsPage.test.jsx` (list, empty,
  error + retry).
