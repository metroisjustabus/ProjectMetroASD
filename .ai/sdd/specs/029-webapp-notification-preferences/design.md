# Design

## Core
- `AuthSettings.NotificationURL` from `NOTIFICATION_URL`; `Auth.notification` is a second
  `ticketingClient` (renamed internally to `serviceClient` with a per-service "unavailable" error).
- Routes under `/api/notification` with `noStore`, `authAvailable`, `requirePassenger`; writes also
  `checkCSRF`. Bodies are re-encoded from typed structs (`target_type`, `target_id`; the four
  preference fields) so nothing else is forwarded.
- Compose: `NOTIFICATION_URL=http://notification:8082` for Core in `docker-compose.local.yml` (and dev).

## WebApp
- `web/src/api/notification.js`: `listSubscriptions`, `follow(targetType, targetId)`, `unfollow(id)`,
  `getPreferences`, `savePreferences(prefs)` via `requestCore` (+ CSRF on writes).
- `pages/passenger/AlertsPage.jsx`: new nav entry "Alerts" (passenger only, like "My tickets").
  Names come from the existing network reads (`listLines`, `listStops`, trip stop-schedules).
- `components/FollowButton.jsx`: reads the subscriptions once, shows "Follow" / "Following ✓".
