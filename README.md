# MetroIsJustABus

Public-transport platform for a bus network inspired by Coimbra, Miranda do Corvo and Lousã.
Passengers can look up the network, schedules and live trips, buy and validate tickets,
follow lines and receive disruption notifications. Staff can manage the network and
schedules, register disruptions, validate tickets and inspect occupancy.

Course project for *Automated Software Development* (University of Coimbra, 2026/27),
built with LLMs and AI agents under spec-driven development.

## Quick links

| What | Where |
|---|---|
| **Demo videos (desktop and mobile)** | [`docs/demo/`](docs/demo/README.md) |
| Production (blue/green) | https://debian.tail19f1b3.ts.net |
| Development environment | https://metroisjustabus-dev.tail19f1b3.ts.net |
| Final report | [`docs/report/Relatorio_Final_MetroIsJustABus.tex`](docs/report/Relatorio_Final_MetroIsJustABus.tex) |
| Requirements (FR1–FR20, NFR1–NFR8, assumptions) | [`docs/requirements.md`](docs/requirements.md) |
| Architecture | [`docs/architecture.md`](docs/architecture.md), [`docs/report/architecture-and-processes.md`](docs/report/architecture-and-processes.md) |
| Specs (one folder per feature, with status and evidence) | [`.ai/sdd/specs/`](.ai/sdd/specs/), summary in [`docs/report/estado-specs.md`](docs/report/estado-specs.md) |
| AI usage log and metrics | [`docs/AI_LOGS.md`](docs/AI_LOGS.md), [`docs/report/ai-metrics.md`](docs/report/ai-metrics.md), [`convo_log_files/`](convo_log_files/) |
| Agent directives | [`AGENTS.md`](AGENTS.md) |
| Deployment | [`docs/deploy-dev-vm.md`](docs/deploy-dev-vm.md), [`docs/deploy-prod.md`](docs/deploy-prod.md), [`docs/report/estrategia-deployment.md`](docs/report/estrategia-deployment.md) |
| Security | [`docs/report/seguranca.md`](docs/report/seguranca.md), [`docs/report/testes-seguranca-carga.md`](docs/report/testes-seguranca-carga.md) |
| Milestone checklist | [`docs/deliveries.md`](docs/deliveries.md) |

## Architecture

| Component | Stack | Owns |
|---|---|---|
| Web App | React + Vite (`web/`) | no data; REST only |
| Core Backend | Go + Gin, SQLite (`services/core/`) | users, network, schedules, trips, disruptions; issues JWTs |
| Ticketing & Occupancy | Go + Gin, SQLite (`services/ticketing/`) | ticket types, tickets, validations, occupancy |
| Notification | Go + Gin, SQLite (`services/notification/`) | subscriptions, preferences, notifications |

- Each service has its own database; there is no shared database.
- Synchronous calls use REST with timeouts, retries and fallbacks (NFR2).
- Disruption and ticket events go through RabbitMQ, and consumers are idempotent (NFR3).
- If Ticketing or Notification is down, consultation keeps working (NFR1).
- Caddy serves the web app and the APIs on a single HTTPS origin.

## Run locally

Requires Docker.

```bash
docker compose -f deploy/docker-compose.local.yml up --build
```

Open https://localhost:8443. The demo data is seeded on start. See
[`deploy/docker-compose.local.yml`](deploy/docker-compose.local.yml) for ports and
environment variables.

## Tests

```bash
(cd services/core && go test -race ./...)          # same for services/ticketing and services/notification
(cd web && npm ci && npm run lint && npm test)
(cd e2e && npm ci && npx playwright test)          # end-to-end, against the local stack (e2e/README.md)
```

## CI/CD

GitHub Actions (`.github/workflows/`):

1. `ci-docker.yml` runs:
   - formatting, vet and lint;
   - unit, integration and broker tests per service;
   - a security scan;
   - the container build and verification.
2. A push to `develop` deploys to the development VM (`cd.yml`).
3. A push to `main` deploys to production with a blue/green release behind a manual
   approval gate (`cd-prod.yml`, `deploy/release-prod.sh`).

## Team

João Canais · João Dias · Rafael Gomes · Sofia Saraiva · Rodrigo Rodrigues
