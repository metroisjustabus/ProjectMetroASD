# Design

## Store (`internal/store/delays.go`)

`(*Store).RecordTripDelay(ctx, tripID, input DelayInput, now) (DelayChange, error)` in one transaction:
1. `readStopSchedules`; trip status must be `NORMAL`/`DELAYED` with no `current_disruption_id`, else
   `ErrDisruptionConflict` (409).
2. Read the active `DELAY` row of the trip, if any. If it has the same `first_stop_schedule_id` and
   the trip already has the same `delay_minutes` → return it with `Replayed = true` (DE-04).
3. `writeArrivalDelay` (shared FR6 code) and update `trip_instances.status/delay_minutes`.
4. Close the previous active delay (`RESOLVED`, `end_time = now`). If minutes > 0, insert a new
   `DELAY` row (`ACTIVE`, description, `first_stop_schedule_id`). `current_disruption_id` is not
   touched: it only governs cancellations/diversions (spec 012).

`DelayChange` = `{disruption, trip_status, delay_minutes, closed (previous record or null)}`.

`(*Store).TripEventFacts(ctx, tripID)` returns `trip_template_id`, `line_id`, `service_date`,
`departure_time`, the trip's `stop_ids` in order and a map occurrence id → stop id (for
`skipped_stop_ids`). The history query (`Disruptions`) accepts `DELAY` too.

## Events (`internal/api/events.go`)

```go
type EventPublisher interface { Publish(ctx context.Context, eventType string, payload any) (events.Envelope, error) }
```

`Auth` gets an optional publisher (`SetPublisher`). After a successful create / resolve / delay, the
handler writes the JSON answer and then calls `h.publishAsync(...)`: a goroutine with
`context.WithoutCancel(request ctx)` builds the payload from `TripEventFacts` and calls `Publish`
(own 2 s timeout). Errors → `slog.Warn("event not published", event_type, disruption_id, error)`.
Tests replace the publisher with a fake that records envelopes and can fail.

| Operation | Event |
|---|---|
| delay > 0 (not replayed) | `TripDelayed` (`delay_minutes`) |
| delay = 0 closing an active delay | `DisruptionResolved` of the closed record |
| create CANCELLATION | `TripCancelled` |
| create DIVERSION | `TripDiverted` (`diverted_to_line_id`, `skipped_stop_ids`) |
| resolve | `DisruptionResolved` (`resolved_at = end_time`) |
| resume | none (the resolution was already announced) |

## Wiring

`main.go`: if `RABBITMQ_URL` is set, `events.NewPublisher(url, slog.Default())`, `defer Close()`,
`auth.SetPublisher(p)`; otherwise `slog.Warn("RABBITMQ_URL is not set: Core events are not published")`.
`docker-compose.local.yml` already passes `RABBITMQ_URL` to Core.

## Contract

`contracts/openapi/core.yaml`: new path `/api/trips/{trip_instance_id}/delays` (request, `200`
replay / `201` created, errors) and `DELAY` in the disruption type enum of the history.
