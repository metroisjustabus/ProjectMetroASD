# Independent Service Dockerfiles

## Source

- Task plan ID: Task 5 — M2.2 (CD & Deploy)
- Issue: #5 — Criar Dockerfiles independentes e reproduzíveis para os serviços da arquitetura
- Milestone: M2.2 (CD & Deploy)
- Requirements: NFR5 (containerization), NFR7 (health / observability), NFR1 (each image
  starts independently)
- Owner: Rodrigo Rodrigues
- Priority: Alta
- Branch: `feature/M2-dockerfiles`

## Problem

The repository ships **one** root `Dockerfile` that builds Core and the web app together
(`docs/architecture.md` "Current state"; `tech-stack.md` "Containers"). The four per-service
Dockerfiles — `services/core/`, `services/ticketing/`, `services/notification/`, `web/` —
are **tracked but empty** (`git ls-files '*Dockerfile*'` confirms all five paths exist). The
project requires independently deployable components (NFR4/NFR5), and
`docs/architecture.md` §Next steps #1 lists "one Dockerfile per service plus the web app" as
the next structural change. Until those Dockerfiles exist and build, services cannot be
deployed on their own, and NFR5 is not met beyond the combined root image.

## Intended Outcome

- Four filled Dockerfiles: `services/core/Dockerfile`, `services/ticketing/Dockerfile`,
  `services/notification/Dockerfile`, `web/Dockerfile`.
- `services/core/Dockerfile` and `web/Dockerfile` **build and run locally from a clean,
  fully-tracked checkout**; `/health` (Core, NFR7) and `/` (Web) respond.
- `services/ticketing/Dockerfile` and `services/notification/Dockerfile` are **written
  against** the canonical layout in `docs/architecture.md` §"Layout of a service"; their
  build is **deferred** to their own tasks because those services have no `go.mod` or
  `main.go` yet (`architecture.md` "Current state"; `tech-stack.md` "Not yet in the
  repository").
- No image contains secrets; the Dockerfiles set only public defaults (the ports the
  current code listens on), documented with a comment.
- The root `Dockerfile` and `.github/workflows/*` are **unchanged** in this task.

## Candidate Scope

- Fill the four tracked Dockerfiles (multi-stage Alpine per `tech-stack.md`).
- Add one `.dockerignore` per built image (Core, Web) if not already present.
- Local build + run + `curl` verification for Core and Web.
- One entry in `docs/AI_LOGS.md`.

## Non-goals

- Introducing env-var configuration in Task 5. The services currently run on hardcoded
  defaults; when a service later starts reading env vars, that task changes its Dockerfile
  too (`deploy/.env.example` is a header comment only today — checked 2026-12-08).
- The CI build job for these images (D3 — separate issue).
- Editing the root `Dockerfile` or `ci-docker.yml` / `cd.yml` (D2, D3).
- Scaffolding `go.mod` / `main.go` for Ticketing or Notification (D4).
- RabbitMQ, SQLite volume or `deploy/docker-compose.*.yml` wiring.
- Splitting CI into a build matrix.

## Open Questions For Planning

- **Services do not read env vars yet.** `services/core/main.go` and the web app currently
  run with hardcoded defaults (port `8080` for Go services, nginx's `80` for web). Task 5
  does **not** introduce env-var config: the Dockerfiles document the port each service
  currently uses. When a service later starts reading env vars, that task changes its
  Dockerfile too.
- **Ticketing / Notification code absent.** Their Dockerfiles cannot be built in this task;
  verification is deferred. The follow-up task (the one that adds `main.go` to each service)
  must include "build the Docker image" in its acceptance criteria.