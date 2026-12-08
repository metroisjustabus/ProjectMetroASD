# Plan - Local Docker Compose Setup

## Objective
Provide a reliable, single-command local environment using Docker Compose. All services must boot, connect to their databases, and communicate.

## Proposed Decisions
| ID | Question | Recommendation |
|---|---|---|
| D1 | Include the Web App? | Yes. Run it on port 8080. |
| D2 | Include RabbitMQ? | Yes. Use `rabbitmq:4.1-management`. |
| D3 | Explicit configuration | Map ports explicitly (Core 5000, Ticketing 5001, Notification 8082). Use volumes for SQLite DBs. |
| D4 | Startup Order | Use healthchecks. NFR1 says don't block startup on RabbitMQ, so no depends_on for it. |

## Validation Plan
- `docker compose -f deploy/docker-compose.local.yml up -d --build`
- `docker compose ps` shows all 5 as `Up (healthy)`.
- Stop with `docker compose down`.