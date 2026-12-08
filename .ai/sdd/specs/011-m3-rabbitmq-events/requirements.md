# Requirements - M3 RabbitMQ and Asynchronous Events

## Traceability

- GitHub issue: #31; Plano_Tarefas task 26
- Project requirements: NFR6; related NFR1, NFR2, NFR7, AM-15, AGENTS.md sections 3.3, 3.4, 4.4

## Functional Requirements

### EV-01 - Broker in the local environment

**Acceptance criteria**
- `docker compose -f deploy/docker-compose.local.yml up` starts RabbitMQ with a healthcheck.
- The management UI is reachable locally (port 15672).
- Credentials come from environment variables; no real secret is committed.

### EV-02 - Event contracts

**Acceptance criteria**
- `contracts/events/envelope.json` and the six event schemas are valid JSON Schema (draft 2020-12).
- Every field has a type and description; required fields are listed.
- Timestamps are UTC ISO-8601; ids are UUID strings (AGENTS.md section 5).

### EV-03 - Publishing

**Acceptance criteria**
- Core and Ticketing each have a publisher that builds the envelope (new `event_id`, `occurred_at`
  in UTC) and publishes a persistent message to `metro.events` with routing key = event type.
- If the broker is unreachable, `Publish` returns an error within a bounded time (≤ 2 s) and never
  panics or blocks indefinitely (NFR1, NFR2).

### EV-04 - Consuming

**Acceptance criteria**
- Notification declares the exchange, queue, bindings and DLQ (idempotent declarations).
- A valid event is logged (structured: `event_id`, `event_type`, `producer`) and acked.
- An invalid message (bad JSON, missing envelope field, unknown `event_type`) is rejected without
  requeue and lands in `notification.events.dlq`, with a log line giving the reason.

### EV-05 - Connection failures

**Acceptance criteria**
- Notification starts and serves `/health` and its API when RabbitMQ is down.
- It reconnects automatically with exponential backoff (max 30 s) when the broker comes back,
  without a restart.
- Every connection loss and reconnect attempt is logged.
- `/health` returns 200 and includes the broker state.

### EV-06 - Tests

**Acceptance criteria**
- Unit tests: envelope build/parse, validation of each rejection case, backoff schedule.
- Integration tests (real RabbitMQ): publish → consume; invalid message → DLQ; service boots with
  no broker. They run in CI in a job with a RabbitMQ service container, and are skipped locally
  when `RABBITMQ_URL` is not set.

## Non-functional Constraints

- One new dependency (`amqp091-go`) per module that uses it; nothing else new.
- No service imports another service's code.
- Logs are structured (NFR7).
