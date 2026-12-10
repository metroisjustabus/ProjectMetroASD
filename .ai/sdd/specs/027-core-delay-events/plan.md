# Plan

Member decisions (2026-12-09, João Canais):
- The Core publishes the **four** disruption events (`TripDelayed`, `TripCancelled`, `TripDiverted`,
  `DisruptionResolved`) after each staff operation, not only `TripDelayed`.
- **Best effort** when the broker is down: publish after the commit with the existing 2 s timeout,
  log the failure; the staff request never fails because of the broker (NFR1). No outbox table.

Steps: delay endpoint on top of `ApplyTripDelay` with a `DELAY` row in `disruptions`; an event
builder that reads the trip facts the contracts need; publish after commit from the API layer;
wire the publisher in `main.go` from `RABBITMQ_URL`; OpenAPI; tests.
