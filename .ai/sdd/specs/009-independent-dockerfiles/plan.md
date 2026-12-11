# Plan - Independent Service Dockerfiles

## Objective

Turn the four empty per-service Dockerfiles into working, reproducible, secret-free
container definitions so each service can be built independently (NFR5), with Core and
Web verified locally in this task, and Ticketing / Notification written against the
canonical layout but built in their own tasks. The root `Dockerfile` and the CI/CD
workflows are **not** changed in this task.

## Proposed Decisions

| ID | Question | Recommendation |
|---|---|---|
| D1 | Which images does Task 5 fill? | One per service: `services/core/Dockerfile`, `services/ticketing/Dockerfile`, `services/notification/Dockerfile`, `web/Dockerfile`. Matches `docs/architecture.md` §Next steps #1 and `tech-stack.md` ("multi-stage Alpine"). Human decision, 2026-12-08. |
| D2 | What about the existing root `Dockerfile`? | Unchanged. It is what CI/CD (`ci-docker.yml`, `cd.yml`) currently builds and deploys. Splitting the CI/CD pipeline to the per-service images is a later task. Human decision, 2026-12-08. |
| D3 | Is the CI build job for these images in scope? | No. A CI job that builds the new images is a separate issue. Task 5 evidence is manual local build only, recorded honestly in the PR and AI log. Human decision, 2026-12-08. |
| D4 | Can Notification and Ticketing images be built in this task? | **Ticketing: yes** — `services/ticketing/main.go` is implemented. **Notification: no** — `services/notification/main.go` is a 4-line comment-only stub (checked 2026-12-08). Task 5 builds Ticketing; writes Notification's Dockerfile only. Human decision, 2026-12-08. |
| D5 | Runtime config in the Dockerfiles? | **No new env vars in this task.** Services run on their code defaults (`PORT=5000` for Core, `PORT=5001` for Ticketing, `DB_PATH=ticketing.db`). Dockerfiles document those defaults with a comment; they do **not** set `ENV`. `web/nginx.conf` is replaced with a minimal working config; `/api/...` reverse-proxy is out of scope. When a service starts reading new env vars that must differ per environment, that task also changes the Dockerfile. |
| D6 | Reproducibility evidence without CI? | The deliberate-failure test in `tasks.md` T5 (create an untracked file a Dockerfile references; build must fail or ignore it) plus a clean-checkout build provides local evidence. CI job is a separate issue (D3) and will re-verify the same property once it exists. |

## Work Sequence

1. Human promotes `.status` to `plan:approved` after reviewing D1–D6.
2. requirements → design → tasks, each approved by a human.
3. Implement on branch `feature/M2-dockerfiles` (per `conventions.md` §Git; never on `main`
   or `develop`).
4. Fill `services/core/Dockerfile` and `web/Dockerfile` first; build and verify locally.
5. Fill `services/ticketing/Dockerfile` and **build it**; write `services/notification/Dockerfile`
   against the canonical layout — **do not build** (D4, no code).
6. Add one `.dockerignore` per built image (Core, Web) if not already present.
7. Add the `docs/AI_LOGS.md` entry; open PR to `develop` (referencing Issue #5) from a human.

## Validation Plan

- **DS-01 Core:** clean working tree → `docker build -f services/core/Dockerfile -t
  metro-core services/core` → `docker run --rm -p 8080:8080 metro-core` → `curl -fsS
  localhost:8080/health` returns 200 (NFR7). Paste output.
- **DS-02 Web:** clean working tree → `docker build -f web/Dockerfile -t metro-web web` →
  `docker run --rm -p 8081:80 metro-web` → `curl -fsS localhost:8081/` returns HTML. Paste
  output.
- **DS-05 Deliberate failure for reproducibility (D6):** create a temporary untracked file
  a Dockerfile would reference (e.g. `web/.env.local` for Vite, or a fake binary for Go).
  Rebuild from a checkout that excludes it: build must fail with "file not found", **or**
  the file must be explicitly ignored by `.dockerignore` and never used. Remove the file;
  build passes. Paste both outputs. This is the evidence that "images são construídas sem
  depender de ficheiros locais não versionados" (Issue #5).
- **DS-06 No secrets:** `docker history --no-trunc metro-core | grep -iE
  'PASSWORD|SECRET|TOKEN|KEY'` and the same for `metro-web`; expect no matches. Paste output.
- **DS-03 / DS-04 Ticketing / Notification:** human review against `architecture.md`
  §"Layout of a service". Build deferred (D4). Recorded in the PR body and AI log so
  nothing is claimed that was not verified.

## Evidence To Retain

- Local `docker build` / `docker run` / `curl` output for Core and Web (pasted in the PR).
- Deliberate-failure test output (DS-05).
- `docker history --no-trunc` snippet showing no secrets (DS-06).
- Human review note for Ticketing and Notification Dockerfiles.
- `docs/AI_LOGS.md` entry (next `LOG-NNN`) and
  `convo_log_files/2026-12-08/LOG-NNN-independent-dockerfiles.md`.
- PR to `develop` opened by a human, referencing **Issue #5** (`AGENTS.md` §8 — the agent
  does not commit, push, or open PRs unless explicitly asked).
- **Explicitly absent:** no CI run (D3). Stated honestly in the PR body and the AI log so
  nothing is claimed that was not verified.

## Risks And Mitigations

| Risk | Mitigation |
|---|---|
| No CI proof of reproducibility (D3) | The deliberate-failure test (DS-05) plus a clean-checkout build provides local evidence (D6). The CI job is a separate issue; link that issue from the PR body. |
| Services do not read env vars yet | Task 5 does not introduce env vars; the Dockerfiles document the hardcoded ports with a comment. When a service starts reading env vars, the same task changes the Dockerfile. |
| Ticketing / Notification images cannot be built in Task 5 (D4) | Their Dockerfiles are reviewed against the canonical layout; deferred build is recorded in `tasks.md`, the PR and the AI log. Their build becomes a task-level criterion in the tasks that add code to those services. |
| Root image drift | Root `Dockerfile` unchanged (D2). If CD later switches to per-service images, a follow-up task reconciles the two paths. |
| Alpine build needs CGO or a prebuilt SQLite driver later | First data-touching Dockerfile is a service task, not this one. Documented as a known follow-up; not solved here. |

## Exit Criteria

- Four Dockerfiles filled; **three built and verified** (Core, Ticketing, Web); one
  written-only (Notification, no code).
- `web/nginx.conf` contains a working `server {}` block.
- Core and Web built, run and verified locally from a clean tracked checkout; `/health` and
  `/` return the expected responses.
- Deliberate-failure test passed and recorded (DS-05).
- No secrets in any image; only public defaults baked in (DS-06, DS-07).
- `.dockerignore` present for each built image.
- `docs/AI_LOGS.md` entry added.
- PR to `develop` opened by a human, referencing Issue #5; `.status` moved forward only by
  human action (`plan:approved` → `requirements:approved` → `design:approved` →
  `tasks:approved` → `implementation:done` → `review:done`).