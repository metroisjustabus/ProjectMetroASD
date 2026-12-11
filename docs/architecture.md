<!-- Purpose: describes how the repository is organised into components (services, web app, contracts, deploy), what each folder contains, the current migration state and the open design questions. Complements docs/requirements.md section 6. -->

# Architecture and Repository Structure

The component split (which service does what, and who owns which data) is defined in
`docs/requirements.md` §6 and `AGENTS.md` §3. This document explains how that split is
reflected in the folders of the repository.

## Overview

```
services/
  core/            Core Backend: users, network, schedules, trips, disruptions
  ticketing/       Ticketing & Occupancy: ticket types, tickets, validations, occupancy
  notification/    Notification: subscriptions, preferences, notifications
web/               Web App (React + Vite), passenger UI and staff back-office
contracts/         The agreed interfaces between components (REST + events)
deploy/            Docker Compose files per environment
design/            Visual design preview of the web app (static page, not built; spec 008)
```

```
Web App ──REST──► Core ────────────── publishes ─┐
   │                ▲                             │
   ├──REST──► Ticketing ── REST (timeout/retry) ──┘ ── publishes ─┐
   │                                                              ▼
   └──REST──► Notification ◄──────────── consumes ──────────── RabbitMQ
```

## Running Locally (Task 6)

To start the entire stack (Core, Web, Ticketing, Notification, RabbitMQ):
```bash
docker compose -f deploy/docker-compose.local.yml up -d --build

## Why one folder and one Go module per service

- **Boundaries are enforced by the compiler.** Each service has its own `go.mod`, so it cannot
  import another service's code. Services talk only through REST or events (NFR4,
  `AGENTS.md` §3).
- **Independently deployable.** Each service gets its own image, as required by the project
  statement ("independently deployable supporting components").
- **Explicit interfaces.** The contracts between services live in `contracts/`, in a neutral
  format, and are written before the code.
- **Clear ownership.** One folder per service maps to one owner in the task plan and in
  `.github/CODEOWNERS`.

Trade-off: more setup (one Dockerfile and one CI job per service), and small shared helpers
(health, logging, retry) are copied into each service rather than shared, to avoid coupling.

## Layout of a service

Every service follows the same layout:

| Path | Content |
|---|---|
| `go.mod` | The service's own Go module |
| `main.go` | Startup only: configuration from environment variables, database, migrations, routes, `GET /health` |
| `Dockerfile` | Image for this service only |
| `internal/api/` | HTTP layer: routes, request/response types, JWT and role checks. No business rules |
| `internal/domain/` | Business rules as plain Go, with no database or HTTP. Easiest to unit-test |
| `internal/store/` | SQLite access, transactions, idempotency constraints |
| `internal/events/` | Publishes events to RabbitMQ (Core, Ticketing) |
| `internal/consumer/` | Consumes events from RabbitMQ (Notification) |
| `internal/coreclient/` | REST client for Core with timeout, retries and fallback (Ticketing) |
| `migrations/` | Versioned SQL; an applied migration is never edited |
| `*_test.go` | Tests next to the code they test |

## Components

### `services/core/`

| | |
|---|---|
| Owns | `users`, `stops`, `lines`, `line_stops`, `day_types`, `day_type_exceptions`, `trip_templates`, `trip_instances`, `stop_schedules`, `disruptions` |
| Requirements | FR1–FR8; staff maintenance of network, schedules and disruptions |
| Publishes | `TripDelayed`, `TripCancelled`, `TripDiverted`, `DisruptionResolved` |
| Event flow (spec 027) | Staff delay (`POST /api/trips/{id}/delays`) → `TripDelayed` (0 ends it → `DisruptionResolved`); cancellation → `TripCancelled`; diversion → `TripDiverted`; resolution → `DisruptionResolved`. Sent in the background after the commit, best effort; without `RABBITMQ_URL` nothing is published |

### `services/ticketing/`

| | |
|---|---|
| Owns | `ticket_types`, `passenger_tickets`, `ticket_validations`, `trip_occupancy` |
| Requirements | FR10–FR17 |
| Calls | Core (trip existence and capacity), with timeout, retries and cached fallback (NFR2) |
| Publishes | `TicketPurchased` (after a new purchase commits) and `TicketExpired` (from the expiry job), best effort without outbox (spec 024) |

### `services/notification/`

| | |
|---|---|
| Owns | `subscriptions`, `notification_preferences`, `notifications` |
| Requirements | FR9, FR18–FR20 |
| Consumes | All six events, deduplicated by `event_id` |
| Called by | The Core only, for the WebApp's subscriptions and preferences (`/api/notification/*`, spec 029): the Core checks the passenger session and CSRF and forwards with a service token; Notification down → 503 for those routes only |

If Notification is down, events wait in RabbitMQ and the rest of the system keeps working (NFR1).

### Messaging (spec 011)

```
Core ──────┐                                    ┌─► notification.events ──► Notification
           ├─► metro.events (topic exchange) ───┤        │ invalid / handler error
Ticketing ─┘   routing key = event_type         │        ▼
                                                │   metro.events.dlx ──► notification.events.dlq
```

- **Envelope:** `event_id`, `event_type`, `schema_version`, `occurred_at` (UTC), `producer`,
  `payload` (`contracts/events/`). Messages are persistent JSON with `message_id = event_id`.
- **Publishers** (`services/core/internal/events`, `services/ticketing/internal/events`): connect
  lazily, wait for the broker's confirmation, give up after 2 s and return an error. They never
  retry inline, so a broker outage never blocks a business request.
- **Consumer** (`services/notification/internal/consumer`): manual ack, prefetch 10. Invalid
  messages and handler errors are rejected without requeue and go to the DLQ. It reconnects with
  exponential backoff (1 s doubling, max 30 s); `/health` reports `"broker": "connected"`,
  `"disconnected"` or `"disabled"` and stays 200.
- **Known limitation (decided 2026-12-06, no outbox):** an event whose publish fails while the
  broker is unreachable is lost; the business change is still saved and the publisher's error is
  logged by the caller. A message sent without the persistent flag is also lost if RabbitMQ
  restarts; the project's publishers always set it.

### Matching and deduplication (spec 013)

For each disruption event (`TripDelayed`, `TripCancelled`, `TripDiverted`, `DisruptionResolved`)
the Notification matcher (`services/notification/internal/matcher`):

1. Validates the payload against the contract; an invalid payload goes to the DLQ and nothing is stored.
2. Finds passengers with an **active** subscription to the event's line, one of its stops, its trip
   template or its trip instance (AM-13). A passenger matching several ways counts once.
3. Drops passengers whose preferences turn the type off (FR19). `DisruptionResolved` follows the
   preference of the original type (`disruption_type`). Passengers without saved preferences get
   everything in-app.
4. In **one transaction**: inserts `event_id` into `processed_events` (primary key: a redelivered
   event is ignored, AM-15) and the notifications with
   `deduplication_key = user_id:disruption_id:TYPE` (`UNIQUE`, `ON CONFLICT DO NOTHING`: one per
   passenger, disruption and type, AM-12, even across different events of the same disruption).
5. Delivers: `IN_APP` notifications are read through `GET /api/notifications`; `EMAIL` is
   simulated by a log line. Then marks them `SENT`.

Ticket events are only recorded in `processed_events`: notifications about tickets (FR9) wait for
decision IN-01. Integration tests of different packages share the real queues, so CI runs them
with `go test -p 1`.

### Failure handling (spec 014)

| Failure | What happens |
|---|---|
| Invalid event (breaks the contract) | DLQ at once, `ERROR` log with `event_id` and reason |
| Temporary handler error (e.g. database) | Retried after 0.5 s, 2 s, 5 s; then DLQ. While retrying, the next messages wait (one at a time). On shutdown during a wait the message is requeued, not dead-lettered |
| Email delivery fails | Notification stays `PENDING` but is visible in-app (fallback). The resender (every 30 s) retries after 30 s, 1, 2, 4 min; after 5 failures `ERROR` "delivery given up" |
| Crash between storing and delivering | New notifications are leased to the matcher for 60 s; after that the resender delivers them |
| Broker down | Consumer reconnects (spec 011); `/health` 200 `disconnected`; REST API and resender keep working |
| Notification down | Events wait in `notification.events`; the other services are not affected |

Retries never duplicate effects: event and notification deduplication (spec 013) make every
retry safe, and the resender claims notifications with one `UPDATE ... RETURNING`, so two workers
never send the same one. `/health` adds `pending_notifications`, `failed_deliveries` and
`dlq_messages`. `EMAIL_FAILURE_RATE` (0–1) makes the simulated email fail on purpose.
Simulations and the DLQ recovery procedure: `docs/failure-simulation.md`.

### `web/`

Owns no data. `src/pages/passenger/` and `src/pages/staff/` hold the UI; `src/api/` has one
client per service. If Ticketing is down, ticket pages show the feature as unavailable while
network pages keep working.

### `contracts/`

| Path | Content |
|---|---|
| `openapi/<service>.yaml` | REST contract of each service |
| `events/envelope.json` | Fields common to every event (`event_id`, type, time, payload) |
| `events/<Event>.json` | JSON Schema of each event payload |
| `events/trip-disruption-base.json` | Fields shared by the four Core disruption events |
| `events/examples/<Event>.json` | One valid example per event, used by the contract tests |

### `deploy/`

| File | Use |
|---|---|
| `docker-compose.local.yml` | Local stack built from source |
| `docker-compose.dev.yml` | Development environment on the DEI VM: the whole app from the CI images, deployed by CD on the runner labelled `dev` (spec 023, `docs/deploy-dev-vm.md`) |
| `docker-compose.prod.yml`, `docker-compose.prod-app.yml` | Production, blue/green: what exists once, and one colour of the application (spec 036) |
| `release-prod.sh` | Production release, rollback and status (`docs/deploy-prod.md`) |
| `.env.example` | Configuration names with dummy values; real secrets are never committed |

## Current state (2026-12-06)

| Item | State |
|---|---|
| `services/core/` | Contains the existing skeleton (`/health`, `/api/hello`) and its tests, moved from `backend/` |
| `web/` | Contains the existing React app, moved from `frontend/` |
| `services/ticketing/` | Purchase, validation and occupancy implemented (specs 003–005, PRs #50–#52). Checked by CI |
| `services/notification/` | `GET /health` (spec 010), the event consumer (spec 011), the subscriptions and preferences API with its own SQLite database (spec 012), matching, deduplication and `GET /api/notifications` (spec 013), and retries, resending and failure counts (spec 014). Checked by CI |
| Events | Contracts, publishers in Core and Ticketing (not yet called by any business flow) and the Notification consumer (spec 011). Integration tests run in the CI job `integration-broker` |
| `deploy/docker-compose.prod.yml` | Blue/green production stack and release script (spec 036, 2026-12-11) |
| Images | CI/CD still build **one image**: the root `Dockerfile` (Core + web app). `services/ticketing/Dockerfile` and `services/notification/Dockerfile` exist (spec 011) and are used by the local compose; `services/core/Dockerfile` is still a placeholder |
| `deploy/docker-compose.local.yml` | Rewritten in spec 011: Core (+ web), Ticketing, Notification and RabbitMQ 4.1 with the management UI |

## Observability (NFR7)

All three backend services follow a unified observability strategy:

- **Structured Logging:** The services use Go's standard `log/slog` package to output JSON lines to `stdout`.
- **Request Correlation:** Every incoming HTTP request passes through a middleware that reads the `X-Request-ID` header. If the header is missing, it generates a new UUIDv4. The ID is included in the response headers and in every log line for that request, allowing cross-service tracing.
- **Deep Health Checks:** The `GET /health` endpoints do not blindly return `200 OK`. They ping the database (SQLite). The Notification service also reports its RabbitMQ broker state, pending notifications, and DLQ (Dead Letter Queue) depth. If a critical dependency is down, the service returns `503 Service Unavailable`.

To query logs locally, run `docker compose logs -f <service>` and filter by the `request_id`.

## Next steps

1. Split the images: one Dockerfile per service plus the web app, and a CI/CD matrix.
2. Write the contracts (OpenAPI and event schemas) before implementing endpoints. Event schemas
   done (spec 011).
3. Add RabbitMQ and one database volume per service to the compose files. Done for the local
   compose (spec 011); dev and prod still to do.

## Open questions (team decisions)

1. **FR9 needs ticket holders inside Notification.** Notification cannot read Ticketing's
   database, so it would keep its own copy built from `TicketPurchased` / `TicketExpired`.
   That table is not in the 17-table model. Linked to IN-01, which is still open.
2. **`AGENTS.md` §3.2 lists REST only for Web App → Core / Ticketing,** but passengers manage
   subscriptions in Notification through the web app. **Decided 2026-12-06 (Sofia, spec 012):**
   Web App → Notification REST is allowed; AGENTS.md §3.2 updated.
3. **Reliable event publishing.** If Core saves a change and crashes before publishing, the
   event is lost. The usual fix is an outbox table written in the same transaction, which is
   also not in the model. **Decided 2026-12-06 (Sofia, spec 011):** no outbox for now; accepted
   as a known limitation, see "Messaging" above. To be stated in the final report.
4. **JWT verification** in Ticketing and Notification: shared secret or public key?
5. **Location of system / end-to-end tests,** which span several components.
6. **`trip_occupancy` ownership:** `Dados_Seed.md` says "Ticketing / Core", `AGENTS.md` says
   Ticketing only.
7. **Frontend serving and gateway:** the web app in its own nginx container that forwards
   `/api/...` to the services, or keep serving it from Core.
