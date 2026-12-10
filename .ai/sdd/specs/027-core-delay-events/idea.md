# Idea — Staff delays and Core disruption events (spec 027)

Issue #81 · FR6, FR7, FR8, FR9, NFR1, NFR2, NFR6.

The Core can recalculate arrivals after a delay (spec 011, `ApplyTripDelay`), but nothing calls it:
there is no HTTP route for staff to register a delay. The Core also has an event publisher
(`internal/events`, spec 011-m3), yet no business flow uses it, so no `TripDelayed`,
`TripCancelled`, `TripDiverted` or `DisruptionResolved` event reaches Notification today.
