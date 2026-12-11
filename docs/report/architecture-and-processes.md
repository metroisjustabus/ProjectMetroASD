# Architecture, Traceability & CI/CD Processes

This document is part of the final project report. It details the system architecture, maps requirements to their implementation, and explains the CI/CD pipelines.

## 1. System Architecture

The system is built as a distributed application using a microservices architecture, containerized with Docker and orchestrated locally via Docker Compose.

### 1.1 Components and Responsibilities

| Component | Responsibility | Owns Data (SQLite) |
|---|---|---|
| **Web App** | Passenger UI and Staff back-office. | None (talks via REST) |
| **Core Backend** | Auth (JWT), network, schedules, trip instances, disruptions. | users, stops, lines, line_stops, day_types, day_type_exceptions, trip_templates, trip_instances, stop_schedules, disruptions |
| **Ticketing & Occupancy** | Ticket purchase, validation, and dynamic occupancy calculation. | ticket_types, passenger_tickets, ticket_validations, trip_occupancy |
| **Notification** | Subscriptions, preferences, matching affected passengers, deduplication. | subscriptions, notification_preferences, notifications |
| **RabbitMQ** | Message broker for asynchronous events (`TripDelayed`, `TicketPurchased`, etc.). | None |

### 1.2 Communication Patterns
- **Synchronous (REST):** The Web App talks to the Core over HTTPS (Caddy). The Core checks the session, the role and CSRF, and forwards ticket requests to Ticketing and subscription, preference and notification requests to Notification (spec 029). The only direct read is the public occupancy (`/ticketing/api/occupancy`). Ticketing talks to Core to validate trip instances.
- **Asynchronous (Events):** Core and Ticketing publish events to RabbitMQ. Notification consumes these events to alert passengers without blocking the main business flow.
- **Failure Isolation (NFR1):** If Notification goes down, RabbitMQ queues the messages, and the rest of the system keeps working. No service blocks its startup waiting for RabbitMQ. Known limitation: there is no outbox, so an event published while the broker is unreachable is lost; the business change is still saved (`docs/architecture.md`).

---
## 2. Traceability Matrix

Every requirement is mapped directly to its implementation file and test file based on the source code in `develop`.

### 2.1 Functional Requirements (FR)
| Requirement | Description | Implementation Evidence (Exact File & Function) | Test Evidence |
|---|---|---|---|
| **FR1** | Auth (JWT) | `services/core/internal/api/auth.go` (`NewAuth`, `login`, `signup`), `services/core/internal/api/auth_limits.go`, `services/core/internal/store/auth.go` (`CreateUser`) | `services/core/internal/api/auth_test.go`, `services/core/internal/store/auth_test.go` |
| **FR2-FR3** | Network & Stop Details | `services/core/main.go` (`api.RegisterNetwork`), `services/core/internal/api/network.go` (`lines`, `stops`), `services/core/internal/store/network.go` | `services/core/internal/api/network_test.go` (`TestLinesAndStops`) |
| **FR4-FR5** | Stop Schedules & Timetables | `services/core/internal/api/network.go` (`stopTimetable`), `services/core/internal/store/stop_timetable.go` (`Timetable`) | `services/core/stop_timetable_test.go` (`TestStopTimetableEndpoint`), `services/core/internal/api/network_test.go` |
| **FR6** | Trip Delays (Recalculation) | `services/core/internal/store/stop_schedules.go` (`ApplyTripDelay`), `services/core/internal/domain/trip_projection.go` (`projectDelayedTrip`), `services/core/internal/store/delays.go` (`RecordTripDelay`, staff delays) | `services/core/stop_schedules_test.go` (`TestTripStopSchedulesEndpointAfterNetworkUpgrade`), `services/core/internal/store/stop_schedules_test.go`, `services/core/internal/store/delays_test.go` |
| **FR7-FR8** | Cancellations & Diversions | `services/core/internal/api/disruptions.go` (`createDisruption`, `resolveDisruption`), `services/core/internal/store/disruptions.go` (`CreateDisruption`, `projectDisruption`), `services/core/internal/domain/trip_projection.go` (`projectCancelledTrip`, `projectDivertedTrip`) | `services/core/internal/api/disruptions_test.go`, `services/core/internal/domain/trip_projection_test.go` |
| **FR9** | Disruption Notifications (partial: ticket holders wait for team decision IN-01; subscribers are covered by FR20) | `services/core/internal/api/events.go` (`publishAfterCommit`), `services/core/internal/events/publisher.go` (`Publish`), `services/core/internal/events/payloads.go` | `services/core/internal/events/publisher_test.go`, `services/core/internal/events/integration_test.go` |
| **FR10** | Ticket Acquisition | `services/ticketing/internal/api/tickets.go` (`purchaseTicket`), `services/ticketing/internal/store/tickets.go` (`PurchaseTicket`) | `services/ticketing/internal/api/api_test.go`, `services/ticketing/internal/store/store_test.go` |
| **FR11** | Passenger Owned Tickets | `services/ticketing/internal/api/tickets.go` (`listMyTickets`, `toTicketJSON`) | `services/ticketing/internal/api/api_test.go` |
| **FR12** | Ticket Revocation (Expiry) | `services/ticketing/internal/expiry/job.go` (`Run`, `RunOnce`), `services/ticketing/internal/store/tickets.go` (`ExpireTickets`) | `services/ticketing/internal/expiry/job_test.go` |
| **FR13** | Ticket Validation | `services/ticketing/internal/api/validations.go` (API), `services/ticketing/internal/domain/validation.go` (`Validate`), `services/ticketing/internal/store/validations.go` (`ValidateTicket`, `validateOnce`) | `services/ticketing/internal/api/validations_test.go`, `services/ticketing/internal/domain/validation_test.go`, `services/ticketing/internal/store/validations_test.go` |
| **FR14** | Ticket Inspection | `services/ticketing/internal/store/validations.go` (`ListValidations`), `services/ticketing/internal/api/validations.go` (Staff endpoint) | `services/ticketing/internal/api/validations_test.go` |
| **FR15-FR17** | Occupancy Monitoring & Calculations | `services/ticketing/internal/api/occupancy.go` (API), `services/ticketing/internal/domain/occupancy.go` (`Occupancy`, `Thresholds`), `services/ticketing/internal/store/occupancy.go` (`recomputeOccupancy`) | `services/ticketing/internal/api/occupancy_test.go`, `services/ticketing/internal/domain/occupancy_test.go` |
| **FR18-FR20** | Subscriptions & Alerts | `services/notification/internal/matcher/matcher.go` (`Handle`, `prefs.Wants`, `m.store.FindSubscribers`), `services/notification/internal/consumer/consumer.go` (`Run`, `process`), `services/notification/internal/api/subscriptions.go`, `services/notification/internal/api/preferences.go`, `services/notification/internal/api/notifications.go`, `services/core/internal/api/notification.go` (`registerNotification`) | `services/notification/internal/matcher/matcher_test.go`, `services/notification/internal/consumer/consumer_test.go`, `services/notification/internal/api/api_test.go`, `services/core/internal/api/notification_test.go` |

### 2.2 Non-Functional Requirements (NFR)
| Requirement | Description | Implementation Evidence (Exact File & Function) | Test Evidence |
|---|---|---|---|
| **NFR1** | Failure Isolation | `services/core/internal/api/ticketing.go` (`ticketingUnavailable`), `services/core/internal/store/trip.go` (`MemoryTripStore`), `services/notification/internal/consumer/consumer.go` (`Run` reconnects) | `services/core/internal/api/auth_test.go`, `services/core/internal/events/publisher_test.go` (`TestPublishFailsFastWhenBrokerDown`) |
| **NFR2** | Communication Failures | `services/core/internal/api/ticketing.go` (`ticketingClient.send` with retries), `services/core/internal/events/publisher.go` (`DefaultTimeout`) | `services/core/internal/api/auth_test.go` (`TestTicketingRetriesTransientFailure...`) |
| **NFR3** | Idempotency | `services/ticketing/internal/store/validations.go` (`ValidateTicket`, `lookupValidation`), `services/core/internal/api/ticketing.go` (`purchase` requires header) | `services/ticketing/internal/store/validations_test.go`, `services/core/internal/api/auth_test.go` |
| **NFR4** | Multi-Component | Independent Go modules: `services/core/go.mod`, `services/ticketing/go.mod`, `services/notification/go.mod` | — |
| **NFR5** | Containerization | `services/core/Dockerfile`, `services/ticketing/Dockerfile`, `services/notification/Dockerfile`, `web/Dockerfile`, `Dockerfile` (Core + Web App image used by CD), `deploy/docker-compose.local.yml`, `deploy/docker-compose.dev.yml` | `build-and-verify` CI job (PR #67, #69, #109) |
| **NFR6** | Sync + Async Comm | `services/core/internal/events/publisher.go` (async), `services/notification/internal/consumer/consumer.go` (RabbitMQ consumer) | `services/core/internal/events/publisher_test.go`, `services/notification/internal/consumer/integration_test.go` |
| **NFR7** | Observability | `services/core/internal/api/middleware.go` (`RequestIDMiddleware`), `services/core/internal/api/router.go` (`structuredLogger`), `services/ticketing/internal/api/middleware.go`, `services/notification/internal/api/middleware.go`; `/health` pings the database and answers 503 when it is unavailable | `services/core/main_test.go` (`TestRequestIDInHeaderAccessLogAndErrorLog`, `TestHealthReturns503WhenDatabaseClosed`), `services/notification/internal/api/api_test.go` |
| **NFR8** | Code-Base Changes | `.github/workflows/ci-docker.yml` (runs `go test -race`, `gofmt`, `ESLint`, and reports `govulncheck`, `gosec` and `npm audit`) | CI Runs |
| **Security** (AGENTS.md §6) | Authentication, authorisation, isolation, hardening | `services/core/internal/api/auth.go`, `services/core/internal/api/auth_limits.go`, `services/ticketing/internal/api/auth.go`, `services/notification/internal/api/auth.go`, `deploy/Caddyfile` | `docs/report/seguranca.md`, `deploy/security-check.py`, `services/core/internal/api/auth_test.go`, `services/core/internal/api/auth_limits_test.go` |


## 3. CI/CD Pipelines

The project uses GitHub Actions for Continuous Integration (CI) and Continuous Deployment (CD).

### 3.1 Continuous Integration (CI) Gates
The CI pipeline (`.github/workflows/ci-docker.yml`) runs on every push and pull request to `develop` and `main`. It acts as a gate to prevent broken code from merging.

1. **Quality Gates:**
   - `quality-go` job: runs `gofmt -l .` and `go vet ./...` (plus `go vet -tags=integration ./...`) on a matrix of all three Go services (`core`, `ticketing`, `notification`).
   - `quality-web` job: runs `npm run lint` (ESLint) on the React Web App.
2. **Testing Gates:**
   - `tests` job: runs `go test -race ./...` on the matrix of all three Go services (NFR3, NFR8).
   - `integration-broker` job: spins up a real RabbitMQ service in GitHub Actions and runs `go test -p 1 -race -count=1 -tags=integration -run Integration -v ./...` for the Go services.
   - `quality-web` job: runs `npm test` (Vitest) for the Web App.
3. **Build Gates:**
   - `build-and-verify` job: builds the Core + Web App image, runs it and checks `/health`, `/api/hello` and `/`; then builds the Ticketing and Notification images and checks their `/health` without a broker (NFR1).

4. **Security report (does not block):**
   - `security-scan` job: runs `govulncheck` and `gosec` on the three Go services and `npm audit --omit=dev` on the Web App. Findings, fixes and accepted risks: `docs/report/seguranca.md`.

*Team rule (`docs/GITHUB_GUIDELINES.md`): a PR needs green CI and at least one human review. GitHub does not enforce it, because branch protection is not configured on `develop`.*

### 3.2 Continuous Deployment (CD) Flow
The CD pipeline (`.github/workflows/cd.yml`) is triggered by the `deploy-dev` job in the CI workflow, which runs only when code is pushed to the `develop` branch.

1. **Build & Push:** On a push to `develop` or `main`, the `build-and-verify` job pushes the three tested images (Core + Web App, Ticketing, Notification) to the GitHub Container Registry (GHCR), tagged with the commit SHA (`$GITHUB_SHA`). If the branch is `main`, it also pushes the `latest` tags.
2. **Deploy to Dev:** The `deploy-and-verify-dev` job in `cd.yml` runs on the self-hosted runner of the DEI VM (label `dev`, `docs/deploy-dev-vm.md`). It pulls the `IMAGE_TAG` (the commit SHA) and runs `docker compose -f deploy/docker-compose.dev.yml up -d --wait --wait-timeout 120 --remove-orphans`, which starts RabbitMQ, the three services and Caddy. The `--wait` flag makes the deployment fail if the health checks do not pass within 120 seconds (NFR7).
3. **Production:** on a push to `main`, the `deploy-prod` job calls `cd-prod.yml`, which waits for a reviewer of the `production` environment and runs `deploy/release-prod.sh <SHA>` on the runner labelled `prod`. It is a blue/green release: the new version starts next to the live one, is tested, and only then Caddy moves the visitors. The same workflow rolls back by hand. Strategy: `docs/report/estrategia-deployment.md`; server setup: `docs/deploy-prod.md` (issue #36).
