# Architecture, Traceability and CI/CD Report

This document fulfills Task 31. It provides a high-level summary of the implemented system architecture, a traceability matrix mapping requirements to implementation evidence, and an explanation of the CI/CD pipelines and their quality gates.

## 1. System Architecture

The system is split into independently deployable components, communicating via REST (synchronous) and RabbitMQ (asynchronous). 

### 1.1 Component Responsibilities (NFR4)
No service shares a database. Each owns its SQLite instance and accesses others only via APIs or events.

| Component | Responsibility | Owns Tables |
|---|---|---|
| **Web App** (React) | Passenger UI and Staff back-office. | None (Same-origin client) |
| **Core Backend** (Go) | Auth, network, schedules, trips, disruptions. Publishes disruption events. | `users`, `stops`, `lines`, `line_stops`, `day_types`, `trip_templates`, `trip_instances`, `stop_schedules`, `disruptions` |
| **Ticketing** (Go) | Ticket purchase, wallet, validation, occupancy. Publishes ticket events. | `ticket_types`, `passenger_tickets`, `ticket_validations`, `trip_occupancy` |
| **Notification** (Go) | Subscriptions, preferences, matching passengers to disruptions, deduplicated notifications. | `subscriptions`, `notification_preferences`, `notifications` |
| **RabbitMQ** | Message broker for async events (`metro.events` topic exchange). | None |
| **Caddy** | Reverse proxy providing TLS (HTTPS) and routing UI/API traffic. | None |

### 1.2 Failure Isolation (NFR1, NFR2)
- **Independent Startups:** No service refuses to boot if another is down or if RabbitMQ is missing.
- **REST Fallbacks:** If Ticketing is down, the Web App shows ticketing features as unavailable while network pages continue working. If Notification is down, events queue in RabbitMQ.
- **Timeouts:** Synchronous REST calls (e.g., Ticketing → Core) have timeouts, retries, and fallbacks.

### 1.3 Sync vs Async Communication (NFR6)
- **Sync (REST):** Direct queries (Web App → Core/Ticketing/Notification) and Ticketing checking trip capacity in Core. The Web App acts as a same-origin client, with Caddy routing `/api/*` to the correct backend.
- **Async (Events):** Disruptions (`TripDelayed`, `TripCancelled`, `TripDiverted`, `DisruptionResolved`) and tickets (`TicketPurchased`, `TicketExpired`). Business flows never call Notification synchronously.

## 2. Traceability Matrix

The following table maps the requirements to their code implementation, automated test evidence, and recent integration PRs (M3 milestone).

| Req ID | Description | Implementation | Automated Test Evidence | PRs / Specs |
|---|---|---|---|---|
| **FR1** | Auth & Roles (JWT) | `services/core/internal/api/auth.go` | `core/internal/api/auth_test.go` | PR #108, #105 |
| **FR2–FR5** | Network, lines, stops, schedules | `services/core/internal/api/network.go` | `core/internal/api/network_test.go` | PR #111, #103 |
| **FR5–FR8** | Disruptions (delays, cancellations) | `services/core/internal/api/disruptions.go` | `core/internal/api/disruptions_test.go` | PR #101, #100 |
| **FR9, FR18–20** | Subscriptions & Notifications | `services/notification/internal/matcher` | `notification/internal/matcher/matcher_test.go` | PR #112, #102 |
| **FR10–14** | Tickets (buy, wallet, validate) | `services/ticketing/internal/api` | `ticketing/internal/api/validations_test.go` | PR #104, #105 |
| **FR15–17** | Occupancy & Capacity | `services/ticketing/internal/domain/occupancy.go` | `ticketing/internal/domain/occupancy_test.go` | PR #106, #103 |
| **NFR1** | Failure isolation | Decoupled via RabbitMQ; REST fallbacks | Integration tests without broker | Spec 011 |
| **NFR3** | Idempotency | `ticketing/internal/store` (UNIQUE) | `ticketing/internal/api/api_test.go` | PR #104 |
| **NFR4** | Independent components | Docker Compose; separate `go.mod` | CI matrix builds/smoke tests each image | Specs 009, 011, 015 |
| **NFR7** | Observability | `GET /health` and structured JSON logs | CI smoke test curls `/health` | PR #108 |
| **NFR8** | Automated tests | `go test -race`, `npm test` | `.github/workflows/ci-docker.yml` | PR #105, #107 |

## 3. CI/CD Pipelines and Gates

### 3.1 Continuous Integration (CI)
Defined in `.github/workflows/ci-docker.yml`. Runs on every push and PR to `develop` and `main`. It acts as a **quality gate**:
1. **`quality-go`:** Runs `gofmt` and `go vet` (including integration tags).
2. **`quality-web`:** Runs `npm run lint` and `npm test` (Vitest).
3. **`tests`:** Runs `go test -race ./...` for Core, Ticketing, and Notification.
4. **`integration-broker`:** Spins up RabbitMQ and runs integration tests to verify event logic.
5. **`build-and-verify`:** Builds the Docker images (combined root image, plus separate Ticketing/Notification images) and runs a local smoke test to ensure they return HTTP 200 on `/health`.

### 3.2 Continuous Deployment (CD)
Defined in `.github/workflows/cd.yml` and triggered by CI upon a successful push to `develop`.
- **Publish:** CI pushes the images to GHCR tagged with the commit SHA.
- **Deploy to Dev:** The `deploy-and-verify-dev` job runs on the self-hosted `dev` runner. It pulls the images and runs `docker compose -f deploy/docker-compose.dev.yml up -d --wait`.
- **Deployment Gate:** The `--wait` flag makes the deployment fail if any service (Core, Ticketing, Notification, RabbitMQ, Caddy) fails its health check within 120 seconds.
- **Production:** The production deployment is currently stubbed (commented out) in `cd.yml` for the final release.