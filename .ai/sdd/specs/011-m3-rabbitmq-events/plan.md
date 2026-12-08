# Plan - M3 RabbitMQ and Asynchronous Events

## Objective

Provide a working, documented async path (producer → RabbitMQ → consumer) with an agreed event
format, so the disruption and notification tasks can build on it (NFR6).

## Proposed Decisions

1. **Client library:** `github.com/rabbitmq/amqp091-go`, the official RabbitMQ Go client. New
   dependency, justified in the PR (AGENTS.md section 2).
2. **Topology:**
   - one durable **topic exchange** `metro.events`; routing key = event type (`TripDelayed`, ...);
   - one durable queue `notification.events`, bound for all six event types;
   - dead-letter exchange `metro.events.dlx` and queue `notification.events.dlq`.
3. **Envelope** (all events): `event_id` (UUID), `event_type`, `occurred_at` (UTC ISO-8601),
   `producer` (`core` | `ticketing`), `schema_version` (integer, starts at 1), `payload`.
4. **Payloads** use the column names from Dados_Seed (see design). They carry every id Notification
   needs to match subscriptions (line, stops, trip template, trip instance) so it never has to call
   Core synchronously while processing.
5. **Messages** are persistent JSON (`content_type: application/json`), `message_id` = `event_id`.
6. **Publisher:** never blocks or fails the business request. If the broker is unavailable it
   returns an error that the caller logs; it does not retry inline. Lost events while the broker is
   down are a known gap (outbox not in the model; raised as an open question).
7. **Consumer:** manual ack, prefetch 10. Valid envelope → log and ack. Invalid JSON or envelope →
   reject without requeue → DLQ. Reconnects with exponential backoff (1s doubling, max 30s).
8. **Startup:** no service waits for the broker to boot (AGENTS.md section 3.4). `/health` keeps
   returning 200; it also reports `"broker": "connected" | "disconnected"` for Notification.
9. **Shared code:** none. Each service has its own small package; services never import each
   other (NFR4).
10. **Configuration:** `RABBITMQ_URL` env var; dev value in `deploy/.env.example`.

## Work Sequence

1. Event contracts (JSON Schemas) — share with Rafa and João Canais before coding.
2. Broker in local compose.
3. Notification consumer + health status.
4. Core and Ticketing publisher packages.
5. Tests (unit + integration) and CI integration job.
6. Docs, AI log, Plano_Tarefas.

## Open Questions (need a human answer before `plan:approved`)

1. **Local compose:** `docker-compose.local.yml` is broken and belongs to Rodrigo (task 6). May this
   spec rewrite it to run core, ticketing, notification and rabbitmq, or only add rabbitmq?
2. **Ticketing publisher:** may this spec add the publisher package to `services/ticketing`
   (João Canais's service), without wiring it into purchase/expiry?
3. **Event payload agreement:** Rafa (Core disruptions) and João Canais (Ticketing) should confirm
   the payload fields.
4. **Outbox:** accept "events published while the broker is down are lost" for now, or add an
   outbox table (not in the 17-table model)?

## Exit Criteria

All four acceptance criteria of issue #31 are demonstrated by tests and a local compose run.

## Decisions (2026-12-06, Sofia)

1. **Local compose:** this spec rewrites `deploy/docker-compose.local.yml` to run core, ticketing,
   notification and rabbitmq, because the issue must be tested now and cannot wait for task 6.
   Rodrigo (task 6 owner) must be told it was changed. The per-service images need Dockerfiles, so
   the placeholder `services/ticketing/Dockerfile` and `services/notification/Dockerfile` are
   filled in with a minimal build (overlaps with task 5, Rodrigo; also to be told).
2. **Ticketing publisher:** yes, added to `services/ticketing/internal/events`, not wired into
   purchase/expiry.
3. **Payloads:** the fields in design.md are taken as confirmed.
4. **Outbox:** not added. Known limitation, to be stated in the docs and the report: an event
   published while the broker is unreachable is lost (the publisher returns an error and the
   caller logs it); the business change itself is still saved.
