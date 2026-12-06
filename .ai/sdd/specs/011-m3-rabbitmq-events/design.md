# Design - M3 RabbitMQ and Asynchronous Events

## Traceability

Requirements EV-01 to EV-06; NFR6, NFR1, NFR2, NFR7, AM-15.

## Topology

```
Core ──┐                                   ┌─► notification.events ──► Notification consumer
       ├─► exchange metro.events (topic) ──┤        │ reject (no requeue)
Ticketing┘   routing key = event_type      │        ▼
                                           │   metro.events.dlx ──► notification.events.dlq
```

All declarations are durable and repeated by every consumer start (declaring is idempotent).
Publishers declare only the exchange.

## Envelope (`contracts/events/envelope.json`)

| Field | Type | Notes |
|---|---|---|
| `event_id` | UUID string | New per event; also AMQP `message_id`. Consumers deduplicate by it (#28) |
| `event_type` | enum | `TripDelayed`, `TripCancelled`, `TripDiverted`, `DisruptionResolved`, `TicketPurchased`, `TicketExpired` |
| `schema_version` | integer | `1` |
| `occurred_at` | string, date-time | UTC (MI-09) |
| `producer` | enum | `core`, `ticketing` |
| `payload` | object | One of the schemas below |

## Payloads (column names from Dados_Seed)

Common to the four Core events (`TripDelayed`, `TripCancelled`, `TripDiverted`, `DisruptionResolved`):

| Field | Source |
|---|---|
| `disruption_id` | `disruptions.id` |
| `disruption_type` | `disruptions.type` (DELAY, CANCELLATION, DIVERSION) |
| `trip_instance_id` | `trip_instances.id` |
| `trip_template_id` | `trip_instances.trip_template_id` |
| `line_id` | `trip_templates.line_id` |
| `service_date` | `trip_instances.date` |
| `departure_time` | `trip_templates.departure_time` |
| `stop_ids` | stops of the trip (`stop_schedules.stop_id`), for STOP subscriptions |
| `description` | `disruptions.description` |

Extra fields:
- `TripDelayed`: `delay_minutes` (int ≥ 0).
- `TripDiverted`: `diverted_to_line_id` (nullable), `skipped_stop_ids` (array).
- `DisruptionResolved`: `resolved_at` (date-time).

Ticket events:
- `TicketPurchased`: `ticket_id`, `user_id`, `ticket_type_id`, `line_restriction_id` (nullable),
  `purchase_timestamp`, `valid_until`, `remaining_journeys` (nullable = unlimited, AGENTS.md 5.5).
- `TicketExpired`: `ticket_id`, `user_id`, `expired_at`.

One event per affected trip instance: a disruption with scope LINE/STOP/PERIOD is expanded by Core
into one event per trip instance (AM-09), all carrying the same `disruption_id`.

## Code Layout

| Path | Content |
|---|---|
| `services/notification/internal/consumer/` | `envelope.go` (types + validation), `consumer.go` (connect, declare, consume loop, reconnect), tests |
| `services/notification/main.go` | Start the consumer in a goroutine; `/health` adds `broker` state |
| `services/core/internal/events/` | `publisher.go` (envelope builder + `Publish(ctx, type, payload)`), tests |
| `services/ticketing/internal/events/` | Same as Core, own copy |

The consumer takes a `Handler` interface (`Handle(ctx, Envelope) error`); for this spec the handler
logs and returns nil. #28 supplies the real handler. Errors from the handler → `Nack(requeue=false)`
→ DLQ (#32 adds bounded retries before that).

Reconnection: on `NotifyClose`, wait `min(2^n s, 30 s)` and retry; the HTTP server is independent
of the consumer goroutine.

Logging: Go standard `log/slog` with a JSON handler (no new dependency).

## Compose (`deploy/docker-compose.local.yml`)

`rabbitmq:3.13-management` with healthcheck `rabbitmq-diagnostics -q ping`, ports 5672 and 15672,
`RABBITMQ_DEFAULT_USER/PASS` from `.env`. Services get `RABBITMQ_URL`. No `depends_on` with
`condition: service_healthy` (services must boot without the broker). Final shape depends on open
question 1 in the plan.

## CI

New job `integration-broker` in `ci-docker.yml` with a `services: rabbitmq` container; runs
`go test -tags=integration ./...` for core, ticketing and notification with `RABBITMQ_URL` set.
`build-and-verify` also needs it. Integration tests use the build tag `integration` so the normal
`tests` job stays broker-free.

## Files Expected To Change

- `contracts/events/*.json` (7 files)
- `services/{core,ticketing}/internal/events/*`, `services/notification/internal/consumer/*`
- `services/notification/main.go`, `services/*/go.mod`, `go.sum`
- `deploy/docker-compose.local.yml`, `deploy/.env.example`
- `.github/workflows/ci-docker.yml`
- `docs/architecture.md`, `docs/AI_LOGS.md`, `docs/planning/Plano_Tarefas.md`
