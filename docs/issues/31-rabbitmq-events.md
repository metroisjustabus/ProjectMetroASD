# Issue #31 — RabbitMQ and asynchronous events (plan task 26, NFR6)

**Spec:** `.ai/sdd/specs/011-m3-rabbitmq-events/` · **Log:** LOG-034 · **Branch:** `feature/M3-rabbitmq-events`

## What the issue asked for

Set up the message broker so services can send events (disruptions, tickets) to Notification
without calling it directly, and so a broker or Notification outage never breaks the other services.

## What was done

- **Event contracts** in `contracts/events/`: a common envelope (`event_id`, type, time, payload)
  plus JSON schemas and examples for `TripDelayed`, `TripCancelled`, `TripDiverted`,
  `DisruptionResolved`, `TicketPurchased` and `TicketExpired`.
- **Broker layout:**
  - exchange `metro.events` (topic) → queue `notification.events`
  - messages that keep failing go to the dead-letter queue `notification.events.dlq` (via `metro.events.dlx`)
  - all are durable and messages are persistent.
- **Publishers** (library code, not called yet) in `services/core/internal/events/` and
  `services/ticketing/internal/events/`.
- **Consumer** in Notification: manual ack, reconnects on its own, and `/health` reports the broker state.
- **Local stack:** `deploy/docker-compose.local.yml` was rewritten to run Core, Ticketing,
  Notification and RabbitMQ (`rabbitmq:4.1-management`). No service waits for the broker to start (NFR1).
- **CI:** new `integration-broker` job runs the integration tests against a real RabbitMQ.
- New dependency: `github.com/rabbitmq/amqp091-go` (official RabbitMQ Go client).

## What the team needs to know

- **Rafa (Core disruptions) and João Canais (Ticketing):** the publishers exist; you only need to
  call them where the event happens. Payloads must match `contracts/events/`.
- **Rodrigo:** the compose file was rewritten to test the broker. You own it and may refine it.
- **No outbox (known limitation):** if the broker is down when a business action happens, that
  event is lost. See `docs/architecture.md`.
- **Local testing:** the plain `rabbitmq:4.1` image may crash locally; use the compose broker.
