# Requirements - Independent Service Dockerfiles

## Traceability

Task 5 · M2.2 (CD & Deploy) · Issue #5 · Branch `feature/M2-dockerfiles` · Owner Rodrigo Rodrigues.

| Spec requirement | Project requirement | Plan decision |
|---|---|---|
| DS-01 Core image | NFR5, NFR7 | D1 |
| DS-02 Web image | NFR5 | D1 |
| DS-03 Ticketing image | NFR5, NFR7 | D1 |
| DS-04 Notification image (written, build deferred) | NFR5 | D1, D4 |
| DS-05 Reproducible build from clean checkout | NFR5 | D6 |
| DS-06 No secrets in image | AGENTS.md §6 | — |
| DS-07 No secret or environment-specific config baked in | AGENTS.md §2, §6 | D5 |
| DS-08 `/health` present | NFR7 | — |
| DS-09 Root Dockerfile and CI unchanged | AGENTS.md §9.2 | D2, D3 |

## Functional Requirements

### DS-01 - Core Backend image

- `services/core/Dockerfile` builds a runnable Core image: multi-stage Alpine per
  `tech-stack.md`, Go 1.23 builder → minimal Alpine runtime, non-root user.
- Listens on `:5000` — `services/core/main.go` reads `PORT` and defaults to `"5000"`
  when unset. The Dockerfile does **not** set `PORT`; the code's default is the contract.
- `HEALTHCHECK` calls `GET /health` on `:5000` (NFR7).
- Acceptance: clean working tree → `docker build -f services/core/Dockerfile -t metro-core
  services/core` → `docker run --rm -p 5000:5000 metro-core` → `curl -fsS
  localhost:5000/health` returns 200.

### DS-02 - Web App image

- `web/Dockerfile` builds the React/Vite app (`npm ci` + `npm run build`) and serves the
  static output from `nginx:alpine`; non-root runtime user.
- `web/nginx.conf` is currently a comment-only placeholder. Task 5 replaces it with a
  minimal working `server {}` block serving `/usr/share/nginx/html` and a `/healthz`
  endpoint. The reverse-proxy rules for `/api/...` are **out of scope** (separate task).
- `HEALTHCHECK` calls `GET /healthz`.
- Acceptance: clean working tree → `docker build -f web/Dockerfile -t metro-web web` →
  `docker run --rm -p 8081:80 metro-web` → `curl -fsS localhost:8081/` returns the built
  HTML and `curl -fsS localhost:8081/healthz` returns 200.

### DS-03 - Ticketing Dockerfile

- `services/ticketing/Dockerfile` builds a runnable Ticketing image: multi-stage Alpine per
  `tech-stack.md`, Go 1.23 builder → minimal Alpine runtime, non-root user.
- Listens on `:5001` — `services/ticketing/main.go` reads `PORT` and defaults to `"5001"`.
  The Dockerfile does **not** set `PORT`; the code's default is the contract.
- `HEALTHCHECK` calls `GET /health` on `:5001` (NFR7).
- Writes its SQLite DB to the path in `DB_PATH` (default `ticketing.db`). The image does not
  bake a DB file; the DB lives on a volume at runtime.
- Acceptance: clean working tree → `docker build -f services/ticketing/Dockerfile -t
  metro-ticketing services/ticketing` → `docker run --rm -p 5001:5001 metro-ticketing`
  → `curl -fsS localhost:5001/health` returns 200.

### DS-04 - Notification Dockerfile (written, build deferred)

- `services/notification/Dockerfile` follows `docs/architecture.md` §"Layout of a service":
  multi-stage Alpine, non-root, `HEALTHCHECK /health`, `EXPOSE 5001` with a comment.
- **Not built in this task** (D4): `services/notification/main.go` is a 4-line comment-only
  stub with no `func main` (checked 2026-12-08).
- Acceptance: human review against the canonical layout; deferred build recorded in the PR
  body and in `docs/AI_LOGS.md`. The task that implements Notification must add "build the
  Docker image" to its acceptance criteria.

### DS-05 - Reproducible from a clean tracked checkout

- Each Dockerfile builds only from files that are committed. No layer depends on untracked
  local files (e.g. `.env`, `node_modules`, a local DB file, a locally built binary).
- Acceptance: **deliberate-failure test** — create an untracked file that a Dockerfile would
  reference; build must fail with "file not found" (or the file must be explicitly ignored
  by `.dockerignore` and never used). Remove the file; build passes. Output pasted in the PR
  and AI log.

## Non-functional Constraints

- **DS-06 — No secrets.** No credentials, tokens, keys or `.env` content in image layers,
  build args or `ARG`/`ENV` defaults. `docker history --no-trunc <image>` shows nothing
  sensitive.
- **DS-07 — No secret or environment-specific config baked in.** Dockerfiles set no `ENV`
  for service configuration; the code's defaults apply (`PORT=5000` for Core, `PORT=5001`
  for Ticketing, `DB_PATH=ticketing.db` for Ticketing). Only standard build paths and the
  `nginx.conf` are baked in. When a service starts reading new env vars that must differ per
  environment, the task that introduces them also changes the Dockerfile.
- **DS-08 — `/health` present.** Core and Ticketing images' `HEALTHCHECK` hit `/health`;
  Web image's hits `/healthz` (NFR7).
- **DS-09 — Root `Dockerfile` and CI unchanged.** No edit to the root `Dockerfile`,
  `ci-docker.yml` or `cd.yml` in this task (D2, D3). `web/nginx.conf` **is** edited
  (see DS-02).

## Evidence Requirements

- Local `docker build` / `docker run` / `curl` output for DS-01, DS-02 and DS-03, pasted in
  the PR.
- `docker history --no-trunc` snippet showing no secrets, for the three built images
  (DS-06).
- Deliberate-failure test output for DS-05.
- Human review note for DS-04.
- `docs/AI_LOGS.md` entry (next `LOG-NNN`); session record in
  `convo_log_files/2026-12-08/LOG-NNN-independent-dockerfiles.md`.
- **Absent by design:** no `.env.example` change (Task 5 does not introduce env vars);
  no CI run (D3). Both stated honestly in the PR body so nothing is claimed that was not
  verified.

## Approval

Awaiting approver (not the code writer). See `plan.md` D1–D6 and `AGENTS.md` §7.