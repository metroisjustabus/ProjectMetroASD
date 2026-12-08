# Technical Design

## Navigation and Authorisation

Add a Staff-only inspection link to the application navigation in `web/src/App.jsx` and support direct URL entry with the same Staff gate. Use `getSession()` in `web/src/auth.js` before rendering the panels or issuing requests. Ticketing authenticates the bearer token and enforces the STAFF role for validation history. Clear protected results and stop refreshes when the session ends or loses access. Preserve the existing public occupancy contract used by passengers.

## Read Contracts

The initial contract review used `dd80236`. The Staff branch integrated `develop` (`263bf39`, including PR #63) at `3e0692a`. See `contracts/openapi/ticketing.yaml`, `services/ticketing/internal/api/router.go` and `web/src/api/ticketing.js`. Paths are relative to the configured Ticketing service base URL.

| Operation | Request | Use |
|---|---|---|
| Ticket history | `GET /api/validations?ticket_id=…` with bearer token | Show ticket usage in the order returned by the service. |
| Trip inspection | `GET /api/validations?trip_instance_id=…` with bearer token | Inspect a dated trip. The service requires exactly one of the two filters. |
| Trip occupancy | `GET /api/occupancy/{trip_instance_id}` | Read `current_occupancy`, `max_capacity`, `remaining` and `updated_at`. The current count incorporates `manual_adjustment`. |

Build queries with `URLSearchParams` and encode the trip identifier in the URL path. Reuse timeout and error handling from the Ticketing client. In ticket mode, load occupancy only after an operator explicitly selects a dated trip.

## Shared occupancy client after the merge

In `web/src/api/ticketing.js`, the existing passenger helper `fetchTripOccupancy` reads the single-trip endpoint, maps the JSON to badge fields and converts failures to the UI state `UNAVAILABLE`. Its current result omits `remaining` and `updated_at`. Staff needs both fields and must distinguish a failed request from a successful empty observation. Reuse the underlying HTTP read, exposing these fields and the outcome to Staff while preserving the passenger helper’s return values and timeout behaviour. Keep the existing Ticketing calculation authoritative. The public occupancy read and the authenticated history query retain their separate access rules.

Drive Staff polling from the selected dated trip in the Staff panel. Only occupancy refreshes automatically. A failed refresh may retain the last successful observation for the same trip, labelled as stale. A successful response with null `updated_at` shows “No occupancy data yet”; a valid timestamp with zero occupancy shows zero. Use `formatLisbonDateTime` from `web/src/utils/time.js` for the observation time. Clear the panel on deselection or access loss.

## FR14 Inspection View

Show “Accepted validations for this trip” using ACCEPTED records for the selected dated trip. Keep every outcome in the history. The accepted view represents recorded validations.

## Panel Behaviour

- **Inspection.** Provide a Ticket / Trip selector, a labelled identifier field and Search / Clear actions. Show `ticket_id`, `trip_instance_id`, `validation_timestamp`, `status` and, when available, `stop_id` and `remaining_journeys`. Display UTC timestamps in Europe/Lisbon. Show unlimited journeys when the contract returns null for `remaining_journeys`.
- **Occupancy.** Show the count and maximum, such as “32 / 80 passengers”, alongside remaining places and the last observation time. A null `updated_at` indicates no observation. Show “No occupancy data yet” in that case. Show zero when a valid observation reports zero passengers.
- **Refresh.** Refresh every five seconds while the selected trip’s occupancy panel is open. Load immediately, avoid overlapping requests and discard responses for old selections. Stop refreshes on exit. Following a failed refresh, label any retained value as the last observation and offer a retry.
- **Visual design.** Use English UI text for Task 18. Follow AGENTS.md §9.6, `design/README.md` and `design/index.html`. Reuse the approved palette, Parkinsans and component styles. Support keyboard navigation and a readable narrow-screen layout. Preserve passenger navigation.
