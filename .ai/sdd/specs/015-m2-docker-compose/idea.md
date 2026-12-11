# Local Docker Compose Setup

## Source
- Task plan ID: Task 6 — M2.2 (CD & Deploy)
- Issue: #6
- Milestone: M2.2
- Requirements: NFR5
- Owner: Rodrigo Rodrigues
- Priority: Alta

## Problem
While Task 5 created individual Dockerfiles, there is no single command to spin up the entire stack locally. Developers have to run `docker run` manually for each service, configure networks by hand, and guess the startup order. This makes local testing difficult.

## Intended Outcome
- A single `deploy/docker-compose.local.yml` file.
- Running `docker compose -f deploy/docker-compose.local.yml up -d` starts all services (Core, Web, Ticketing, Notification, RabbitMQ).
- Services communicate over an internal Docker network.
- Dependencies and health checks are respected.
- Start/stop procedure documented in `docs/architecture.md`.