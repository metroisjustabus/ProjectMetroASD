# Design

- `CapacityBadge` gets a `compact` prop (state label + segments, no metrics line) — same tokens.
- `DepartureOption` (TripFinder) calls `readTripOccupancy(departure.trip_instance_id, { signal })`
  in its effect (alongside the stop-schedules read) and renders `<CapacityBadge compact …/>`.
- Manual check: validate a ticket on a trip (staff, Ticketing API) → refresh the planner → the row
  moves from Low to the new value, as in Live Tracking.
