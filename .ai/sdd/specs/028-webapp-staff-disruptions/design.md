# Design

- `web/src/api/disruptions.js`: `listTripDisruptions(tripId)`, `createDisruption(tripId, body)`,
  `recordDelay(tripId, body)`, `resolveDisruption(id, outcome)`, `resumeDisruption(id, body)`; writes go
  through the existing `requestCore` + CSRF header helper used by sign-in/purchase.
- `web/src/pages/staff/StaffDisruptions.jsx` (+ `.css` only if tokens are not enough):
  `TripPicker` (line select, date input, trip list from `listLineTrips`), `TripState` (occurrences
  table + history), `ActionPanel` (forms per SD-04/SD-05).
- Navigation: the staff area gets two tabs, "Inspection" and "Disruptions" (`#staff` and
  `#staff/disruptions`); `SiteChrome` keeps the single "Staff" link.
- Live Tracking already reads `/api/trips/{id}/stop-schedules`, so the passenger view reflects the
  change on its next refresh (manual check, SD-06).
