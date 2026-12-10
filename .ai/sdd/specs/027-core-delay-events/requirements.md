# Requirements

| ID | Requirement | Source |
|---|---|---|
| DE-01 | `POST /api/trips/{trip_instance_id}/delays` with `first_stop_schedule_id`, `delay_minutes` (integer ≥ 0) and `description`. Session + role `STAFF` + CSRF/Origin, like the other disruption writes. 401 / 403 / 400 / 404 / 409 as the disruption routes. | #81, FR6, AGENTS.md §6 |
| DE-02 | The delay is the **total** delay from planned times (AM-10): the existing recalculation runs in the same transaction; earlier stops and other trips keep their times. | FR6, spec 011 AT-01…AT-03 |
| DE-03 | Each accepted delay > 0 is kept as a `disruptions` row (`type=DELAY`, `scope=TRIP`, `ACTIVE`). The previous active delay of the trip is closed (`RESOLVED`, `end_time`), so the history keeps every value (MI-07). `delay_minutes = 0` closes the active delay and sets the trip back to `NORMAL`. | MI-04, MI-07 |
| DE-04 | Repeating the same request (same first occurrence, same minutes, an active delay already recording them) changes nothing and publishes nothing: same answer, `200`. | NFR3 |
| DE-05 | A delay is refused with `409` while the trip is cancelled or diverted (the resume flow of spec 012 handles those). | spec 012 |
| DE-06 | After the commit the Core publishes one event per operation: delay > 0 → `TripDelayed`; cancellation → `TripCancelled`; diversion → `TripDiverted` (`diverted_to_line_id`, `skipped_stop_ids`); resolving a cancellation/diversion, or a delay set to 0 → `DisruptionResolved`. Payloads follow `contracts/events/*.json`. | FR9, NFR6, AM-09 |
| DE-07 | Publishing never blocks nor fails the request: it runs after the response is decided, bounded by the publisher timeout; failures are logged with the event id and type. With no `RABBITMQ_URL` the Core logs once and publishes nothing. | NFR1, NFR2, NFR7 |
| DE-08 | `GET /api/trips/{id}/disruptions` also lists `DELAY` records. | FR6, MI-04 |
| DE-09 | Tests: authorization, invalid input, recalculation, replay, conflict, events published with contract-valid payloads (fake publisher), broker down does not fail the request. | NFR8, AGENTS.md §4.6 |
| DE-10 | Resuming a cancelled or diverted trip with `delay_minutes = 0` also closes a delay recorded before it (`RESOLVED`, `end_time` = resume time), returns it as `closed_delay` and publishes its `DisruptionResolved`. Resuming with a delay keeps the record `ACTIVE`. | Review of PR #100, MI-04, MI-07 |
| DE-11 | Event data (line, departure) comes from the schedule version the trip instance was created from when the Core has versioned schedules (PR #99, `instance_templates`), so editing a schedule does not change the events of older trips. | Review of PR #100, MI-07 |

Out of scope: outbox / guaranteed delivery, delays by line/stop/period scope, `TicketPurchased` /
`TicketExpired` (Ticketing).
