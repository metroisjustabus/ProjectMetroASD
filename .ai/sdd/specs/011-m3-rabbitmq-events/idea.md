# M3 RabbitMQ and Asynchronous Events

## Source

- GitHub issue: #31 ([Task 25][NFR6] Configurar RabbitMQ e eventos assíncronos)
- Plano_Tarefas task ID: 26
- Milestone: M3 - Notifications
- Requirements: NFR6 (sync REST + async events); related NFR1, NFR2, NFR7, AM-15
- Owner: Sofia
- Priority: High

## Problem

The architecture (docs/requirements.md section 6, AGENTS.md section 3.3) sends disruption and ticket
events through a RabbitMQ broker, but nothing exists yet:

- No broker in any compose file; `deploy/docker-compose.local.yml` still points to the removed
  `backend/` and `frontend/` folders.
- `contracts/events/*.json` (envelope + 6 events) contain only a "Not defined yet" comment.
- `services/core/internal/events`, `services/ticketing/internal/events` and
  `services/notification/internal/consumer` are placeholders.
- No Go RabbitMQ client in any module.

Issues #28 (matching), #32 (fault tolerance) and Rafa's Core disruption tasks (21, 22) depend on
this, because they need an agreed event format and a working publish/consume path.

## Intended Outcome (issue #31 acceptance criteria)

1. The broker starts in the local environment.
2. Producers can publish events in the agreed format.
3. Consumers can receive and process events.
4. Connection and processing failures are logged and handled.

## Candidate Scope

- RabbitMQ in the local compose environment.
- JSON Schemas for the envelope and the six events.
- A publisher package in Core and in Ticketing (library code; wiring into business flows belongs
  to the owners of those flows).
- A consumer in Notification that validates the envelope, logs the event and acks it.
- Reconnection with backoff, structured logs, dead-letter queue for unprocessable messages.
- Unit and integration tests; a CI job with a RabbitMQ service container.

## Non-goals

- Deciding who gets notified, deduplication by `event_id`, storing notifications (#28).
- The full retry policy, delivery fallback and failure simulations (#32).
- Publishing events from real Core/Ticketing business flows (tasks 21/22 Rafa, ticketing João Canais).
- Transactional outbox (docs/architecture.md open question 3).
- Production compose and deployment strategy (task 30, Rodrigo).

## Dependencies

- Spec 010 (branch `feature/M3-ci-all-services`, not yet merged): Notification `main.go` and the CI
  matrix. This branch is stacked on it.
