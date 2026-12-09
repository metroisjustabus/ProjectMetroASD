# Architecture, Traceability & CI/CD Processes

This document is part of the final project report. It details the system architecture, maps requirements to their implementation, and explains the CI/CD pipelines.

## 1. System Architecture

The system is built as a distributed application using a microservices architecture, containerized with Docker and orchestrated locally via Docker Compose.

### 1.1 Components and Responsibilities

| Component | Responsibility | Owns Data (SQLite) |
|---|---|---|
| **Web App** | Passenger UI and Staff back-office. | None (talks via REST) |
| **Core Backend** | Auth (JWT), network, schedules, trip instances, disruptions. | users, stops, lines, trips, disruptions |
| **Ticketing & Occupancy** | Ticket purchase, validation, and dynamic occupancy calculation. | ticket_types, passenger_tickets, validations |
| **Notification** | Subscriptions, preferences, matching affected passengers, deduplication. | subscriptions, preferences, notifications |
| **RabbitMQ** | Message broker for asynchronous events (`TripDelayed`, `TicketPurchased`, etc.). | None |

### 1.2 Communication Patterns
- **Synchronous (REST):** The Web App talks to Core and Ticketing. Ticketing talks to Core to validate trip instances.
- **Asynchronous (Events):** Core and Ticketing publish events to RabbitMQ. Notification consumes these events to alert passengers without blocking the main business flow.
- **Failure Isolation (NFR1):** If Notification goes down, RabbitMQ queues the messages, and the rest of the system keeps working. No service blocks its startup waiting for RabbitMQ.

---
## 2. Traceability Matrix

Every requirement is mapped directly to its implementation file and test file based on the actual source code provided.

### 2.1 Functional Requirements (FR)
| Requirement | Description | Implementation Evidence (Exact File & Function) | Test Evidence |
|---|---|---|---|
| **FR1** | Auth (JWT) | `services/core/internal/api/auth.go` (`NewAuth`, `login`, `signup`), `services/core/internal/api/auth_limits.go`, `services/core/internal/store/auth.go` (`CreateUser`) | `services/core/internal/api/auth_test.go`, `services/core/internal/store/auth_test.go` |
| **FR2-FR3** | Network & Stop Details | `services/core/main.go` (`api.RegisterNetwork`), `services/core/internal/api/network.go` (`lines`, `stops`), `services/core/internal/store/network.go` | `services/core/internal/api/network_test.go` (`TestLinesAndStops`) |
| **FR4-FR5** | Stop Schedules & Timetables | `services/core/internal/api/network.go` (`stopTimetable`), `services/core/internal/store/stop_timetable.go` (`Timetable`) | `services/core/main_test.go` (`TestStopTimetableEndpoint`), `services/core/internal/api/network_test.go` |
| **FR6** | Trip Delays (Recalculation) | `services/core/internal/store/stop_schedules.go` (`ApplyTripDelay`), `services/core/internal/domain/trip_projection.go` (`projectDelayedTrip`) | `services/core/main_test.go` (`TestTripStopSchedulesEndpointAfterNetworkUpgrade`), `services/core/internal/store/stop_schedules_test.go` |
| **FR7-FR8** | Cancellations & Diversions | `services/core/internal/api/disruptions.go` (`createDisruption`, `resolveDisruption`), `services/core/internal/store/disruptions.go` (`CreateDisruption`, `projectDisruption`), `services/core/internal/domain/trip_projection.go` (`projectCancelledTrip`, `projectDivertedTrip`) | `services/core/internal/api/disruptions_test.go`, `services/core/internal/domain/trip_projection_test.go` |
| **FR9** | Disruption Notifications | `services/core/internal/events/publisher.go` (`Publish`), `services/core/internal/events/payloads.go` | `services/core/internal/events/publisher_test.go`, `services/core/internal/events/integration_test.go` |
| **FR10** | Ticket Acquisition | `services/ticketing/internal/api/tickets.go` (`purchaseTicket`), `services/ticketing/internal/store/tickets.go` (`PurchaseTicket`) | `services/ticketing/internal/api/api_test.go`, `services/ticketing/internal/store/store_test.go` |
| **FR11** | Passenger Owned Tickets | `services/ticketing/internal/api/tickets.go` (`listMyTickets`, `toTicketJSON`) | `services/ticketing/internal/api/api_test.go` |
| **FR12** | Ticket Revocation (Expiry) | `services/ticketing/internal/expiry/job.go` (`Run`, `RunOnce`), `services/ticketing/internal/store/tickets.go` (`ExpireTickets`) | `services/ticketing/internal/expiry/job_test.go` |
| **FR13** | Ticket Validation | `services/ticketing/internal/api/validations.go` (API), `services/ticketing/internal/domain/validation.go` (`Validate`), `services/ticketing/internal/store/validations.go` (`ValidateTicket`, `validateOnce`) | `services/ticketing/internal/api/validations_test.go`, `services/ticketing/internal/domain/validation_test.go`, `services/ticketing/internal/store/validations_test.go` |
| **FR14** | Ticket Inspection | `services/ticketing/internal/store/validations.go` (`ListValidations`), `services/ticketing/internal/api/validations.go` (Staff endpoint) | `services/ticketing/internal/api/validations_test.go` |
| **FR15-FR17** | Occupancy Monitoring & Calculations | `services/ticketing/internal/api/occupancy.go` (API), `services/ticketing/internal/domain/occupancy.go` (`Occupancy`, `Thresholds`), `services/ticketing/internal/store/occupancy.go` (`recomputeOccupancy`) | `services/ticketing/internal/api/occupancy_test.go`, `services/ticketing/internal/domain/occupancy_test.go` |
| **FR18-FR20** | Subscriptions & Alerts | `services/notification/internal/matcher/matcher.go` (`Handle`, `prefs.Wants`, `m.store.FindSubscribers`), `services/notification/internal/consumer/consumer.go` (`Run`, `process`), `services/notification/internal/api/router.go` (`NewRouter`, `health`) | `services/notification/internal/matcher/matcher_test.go`, `services/notification/internal/consumer/consumer_test.go`, `services/notification/internal/api/api_test.go` |

### 2.2 Non-Functional Requirements (NFR)
| Requirement | Description | Implementation Evidence (Exact File & Function) | Test Evidence |
|---|---|---|---|
| **NFR1** | Failure Isolation | `services/core/internal/api/ticketing.go` (`ticketingUnavailable`), `services/core/internal/store/trip.go` (`MemoryTripStore`), `services/notification/internal/consumer/consumer.go` (`Run` reconnects) | `services/core/internal/api/auth_test.go`, `services/core/internal/events/publisher_test.go` (`TestPublishFailsFastWhenBrokerDown`) |
| **NFR2** | Communication Failures | `services/core/internal/api/ticketing.go` (`ticketingClient.send` with retries), `services/core/internal/events/publisher.go` (`DefaultTimeout`) | `services/core/internal/api/auth_test.go` (`TestTicketingRetriesTransientFailure...`) |
| **NFR3** | Idempotency | `services/ticketing/internal/store/validations.go` (`ValidateTicket`, `lookupValidation`), `services/core/internal/api/ticketing.go` (`purchase` requires header) | `services/ticketing/internal/store/validations_test.go`, `services/core/internal/api/auth_test.go` |
| **NFR4** | Multi-Component | Independent Go modules: `services/core/go.mod`, `services/ticketing/go.mod`, `services/notification/go.mod` | — |
| **NFR5** | Containerization | `services/core/Dockerfile`, `services/ticketing/Dockerfile`, `web/Dockerfile`, `deploy/docker-compose.local.yml` | (PR #67, #69) |
| **NFR6** | Sync + Async Comm | `services/core/internal/events/publisher.go` (async), `services/notification/internal/consumer/consumer.go` (RabbitMQ consumer) | `services/core/internal/events/publisher_test.go`, `services/notification/internal/consumer/integration_test.go` |
| **NFR7** | Observability | `services/core/internal/api/router.go` (`structuredLogger`), `services/notification/internal/api/router.go` (`requestLogger`, `health`), deep `/health` checks | `services/core/main_test.go` (`TestHealthEndpoint`), `services/notification/internal/api/api_test.go` |
| **NFR8** | Code-Base Changes | `.github/workflows/ci-docker.yml` (runs `go test -race`, `gofmt`, `ESLint`) | CI Runs |


## 3. CI/CD Pipelines

The project uses GitHub Actions for Continuous Integration (CI) and Continuous Deployment (CD).

### 3.1 Continuous Integration (CI) Gates
The CI pipeline (`.github/workflows/ci-docker.yml`) runs on every push and pull request to `develop` and `main`. It acts as a gate to prevent broken code from merging.

1. **Quality Gates:**
   - `quality-go` job: runs `gofmt -l .` and `go vet ./...` (plus `go vet -tags=integration ./...`) on a matrix of all three Go services (`core`, `ticketing`, `notification`).
   - `quality-web` job: runs `npm run lint` (ESLint) on the React Web App.
2. **Testing Gates:**
   - `tests` job: runs `go test -race ./...` on the matrix of all three Go services (NFR3, NFR8).
   - `integration-broker` job: spins up a real RabbitMQ service in GitHub Actions and runs `go test -p 1 -race -tags=integration ./...` for the Go services.
   - `quality-web` job: runs `npm test` (Vitest) for the Web App.
3. **Build Gates:**
   - `build-and-verify` job: builds the Docker image, runs it, and waits for `curl http://localhost:5000/health` to succeed before passing.

*If any of these jobs fail, the PR cannot be merged.*

### 3.2 Continuous Deployment (CD) Flow
The CD pipeline (`.github/workflows/cd.yml`) is triggered by the `deploy-dev` job in the CI workflow, which runs only when code is pushed to the `develop` branch.

1. **Build & Push:** The `build-and-verify` job builds the production Docker image and pushes it to the GitHub Container Registry (GHCR), tagged with the commit SHA (`$GITHUB_SHA`). If the branch is `main`, it also pushes the `latest` tag.
2. **Deploy to Dev:** The `deploy-and-verify-dev` job in `cd.yml` runs on a self-hosted runner. It pulls the `IMAGE_TAG` (the commit SHA) and runs `docker compose -f deploy/docker-compose.dev.yml up -d --wait --wait-timeout 60 --remove-orphans`. The `--wait` flag ensures the deployment fails if the `/health` check does not pass within 60 seconds (NFR7).
3. **Production (Manual):** The production deployment (`deploy-prod` job) is currently commented out in `cd.yml`. It is designed to use an SSH action with a rollback mechanism (rolling restart, `curl /health`, and revert to the previous tag if the health check fails).