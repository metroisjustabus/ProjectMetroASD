# Design - Independent Service Dockerfiles

## Traceability

Task 5 · M2.2 (CD & Deploy) · NFR5, NFR7 · Issue #5 ·
Branch `feature/M2-dockerfiles` · Owner Rodrigo Rodrigues.

## Design Summary

One multi-stage Dockerfile per service, built on Alpine per `tech-stack.md` ("Docker,
multi-stage build on Alpine"). Go services: Go 1.23 builder stage → minimal Alpine runtime
→ non-root user → `HEALTHCHECK`. Web: Node 20 builder (`npm ci` + `npm run build`) →
`nginx:alpine` serving static files → non-root → `HEALTHCHECK`. No `ENV` config is baked
into the images; the services' code defaults apply (`PORT=5000`, `PORT=5001`,
`DB_PATH=ticketing.db`). Nothing secret is baked into layers or passed via `ARG`. The root
`Dockerfile` and the CI/CD workflows are **not** touched in this task.

## Components And Interfaces

| Component | Dockerfile | Base | Port | Health |
|---|---|---|---|---|
| Core Backend | `services/core/Dockerfile` | Go 1.23 → `alpine:3.x` | `5000` (code default; no `ENV PORT`) | `HEALTHCHECK /health:5000` |
| Ticketing & Occupancy | `services/ticketing/Dockerfile` | Go 1.23 → `alpine:3.x` | `5001` (code default; no `ENV PORT`) | `HEALTHCHECK /health:5001` |
| Notification | `services/notification/Dockerfile` | Go 1.23 → `alpine:3.x` | `5001` (code default, when implemented) | `HEALTHCHECK /health:5001` |
| Web App | `web/Dockerfile` | Node 20 → `nginx:alpine` | `80` (nginx) | `HEALTHCHECK /healthz` |

The code currently runs with hardcoded defaults (`services/core/main.go` defaults `PORT` to
`"5000"`; `services/ticketing/main.go` defaults `PORT` to `"5001"` and `DB_PATH` to
`"ticketing.db"`). The Dockerfiles document those defaults; they do **not** set `ENV`.
When a service later starts reading new env vars that must differ per environment, that
task also changes the Dockerfile.

Canonical layout of each Go service (`docs/architecture.md` §"Layout of a service"):
`main.go`, `go.mod`, `internal/api`, `internal/domain`, `internal/store`, `internal/events`,
`internal/consumer`, `internal/coreclient` (per service), `migrations/`, `*_test.go`.

`web/nginx.conf` is a comment-only placeholder. Task 5 replaces it with a minimal working
config that serves `/usr/share/nginx/html` and a `/healthz` endpoint. The reverse proxy for
`/api/...` is a separate task.

The Dockerfiles do not open a database or reach another service at boot: each image must
start independently (NFR1; `principles.md` §2). `/health` is a liveness probe, not a
readiness probe; a downstream check is a service task, not a Dockerfile task.

## Data

No schema changes. SQLite files are **volumes at runtime**, never copied into the image.

## Failure Handling

- Each image starts independently and must not require another service to be reachable at
  boot (NFR1; `principles.md` §2).
- `HEALTHCHECK` failure surfaces through `docker inspect` for local verification; acting on
  it (restart / gate deploy) belongs to the CI/CD task.
- No retries or fallbacks live in the image; they live in service code (`AGENTS.md` §3).

## Files Expected To Change

- `services/core/Dockerfile`
- `services/ticketing/Dockerfile`
- `services/notification/Dockerfile`
- `web/Dockerfile`
- `web/nginx.conf` (replace placeholder with a minimal working config)
- `.dockerignore` files, one per built image (Core, Ticketing, Web) — create if missing
- `docs/AI_LOGS.md`
- `.ai/sdd/specs/009-independent-dockerfiles/.status`

## Not Touched

- Root `Dockerfile` (D2)
- `.github/workflows/ci-docker.yml`, `.github/workflows/cd.yml` (D3)
- `deploy/docker-compose.*.yml` (out of scope)
- `deploy/.env.example` (Task 5 does not introduce env vars)
- Any service Go code (`services/*/main.go`, `internal/**`)

## Validation

- **DS-01 Core:** clean working tree → `docker build -f services/core/Dockerfile -t
  metro-core services/core` → `docker run --rm -p 5000:5000 metro-core` → `curl -fsS
  localhost:5000/health` returns 200. Paste output.
- **DS-02 Web:** clean working tree → `docker build -f web/Dockerfile -t metro-web web` →
  `docker run --rm -p 8081:80 metro-web` → `curl -fsS localhost:8081/` returns HTML and
  `curl -fsS localhost:8081/healthz` returns 200. Paste output.
- **DS-03 Ticketing:** clean working tree → `docker build -f services/ticketing/Dockerfile
  -t metro-ticketing services/ticketing` → `docker run --rm -p 5001:5001 metro-ticketing`
  → `curl -fsS localhost:5001/health` returns 200. Paste output.
- **DS-05 Deliberate failure for reproducibility:** create a temporary untracked file the
  Dockerfile would reference (e.g. `web/.env.local` referenced by Vite, or a fake binary
  for the Go build). Rebuild from a checkout that excludes it: build must fail with "file
  not found", **or** the file must be explicitly ignored by `.dockerignore` and never used.
  Remove the file; build passes. Paste both outputs.
- **DS-06 No secrets:** `docker history --no-trunc metro-core | grep -iE
  'PASSWORD|SECRET|TOKEN|KEY'`, and the same for `metro-web` and `metro-ticketing`; expect
  no matches. Paste output.
- **DS-04 Notification:** human review against `architecture.md` §"Layout of a service".
  Build deferred (D4). Recorded in the PR body and AI log.

## Risks

| Risk | Mitigation |
|---|---|
| Services do not read env vars yet | Task 5 does not introduce env vars; the Dockerfiles document the code's default ports with a comment. When a service starts reading env vars, the same task changes the Dockerfile. |
| Alpine build later needs CGO or a prebuilt SQLite driver | The `mattn/go-sqlite3` driver or a pure-Go driver choice lands in the service tasks; this Dockerfile uses `CGO_ENABLED=0` and the pure-Go driver that `tech-stack.md` implies. If CGO is required, the builder stage grows `apk add gcc musl-dev` and the runtime stage grows `libc6-compat`; documented when needed. |
| No CI proof of reproducibility (D3) | Deliberate-failure test (DS-05) + clean-checkout build gives local evidence; CI job is a separate issue, linked from the PR body. |
| Notification cannot be built in this task (D4) | Written only; flagged in `tasks.md`, the PR body and the AI log. Its build is a task-level criterion in the task that implements Notification. |
| Root image drift | Root `Dockerfile` unchanged (D2). If CD later switches to per-service images, a follow-up task reconciles the two paths. |