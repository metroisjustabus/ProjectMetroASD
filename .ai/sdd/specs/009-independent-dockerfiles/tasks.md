# Tasks - Independent Service Dockerfiles

Branch: `feature/M2-dockerfiles` · Issue #5 · Owner Rodrigo Rodrigues ·
Implemented by: Rodrigo Rodrigues

## Task Checklist

- [x] **T1 - `services/core/Dockerfile`** (DS-01, DS-05, DS-06, DS-07, DS-08)
  - Multi-stage Alpine per `tech-stack.md`: Go 1.23 builder → minimal Alpine runtime.
  - `CGO_ENABLED=0`; static binary; non-root runtime user.
  - `EXPOSE 5000` with a comment "`main.go` defaults PORT to 5000".
  - `HEALTHCHECK` calls `GET /health` on `:5000` (NFR7).
  - `.dockerignore` at `services/core/`.
  - Validation: clean working tree → `docker build -f services/core/Dockerfile -t
    metro-core services/core` → `docker run --rm -p 5000:5000 metro-core` →
    `curl -fsS localhost:5000/health` → 200.

- [x] **T2 - `web/Dockerfile` + `web/nginx.conf`** (DS-02, DS-05, DS-06, DS-07, DS-08)
  - Node 20 builder: `npm ci` → `npm run build` (output `web/dist`).
  - Replace `web/nginx.conf` placeholder with a minimal working main config
    (`worker_processes`, `pid /tmp/nginx.pid`, `events {}`, `http { server { ... } }`).
  - Runtime: `nginx:alpine`, non-root (`USER nginx`); listen on **8080** internally
    (privileged ports <1024 need root). `/var/cache/nginx` writable by nginx.
  - `EXPOSE 8080`; `HEALTHCHECK` calls `GET /healthz`.
  - `.dockerignore` at `web/`.
  - Validation: clean working tree → `docker build -f web/Dockerfile -t metro-web web` →
    `docker run --rm -p 8081:8080 metro-web` → `curl -fsS localhost:8081/` → HTML;
    `curl -fsS localhost:8081/healthz` → 200.

- [x] **T3 - `services/ticketing/Dockerfile`** (DS-03, DS-05, DS-06, DS-07, DS-08)
  - Same structure as T1; `CGO_ENABLED=0`.
  - `EXPOSE 5001` with a comment "`main.go` defaults PORT to 5001".
  - `HEALTHCHECK` calls `GET /health` on `:5001`.
  - `VOLUME /data`; the container runs with `WORKDIR /data` so `DB_PATH=ticketing.db`
    resolves to the volume (the DB is not baked into the image). No `ENV` set.
  - `.dockerignore` at `services/ticketing/`.
  - Validation: clean working tree → `docker build -f services/ticketing/Dockerfile -t
    metro-ticketing services/ticketing` → `docker run --rm -p 5001:5001 metro-ticketing`
    → `curl -fsS localhost:5001/health` → 200.

- [x] **T4 - `services/notification/Dockerfile`** (DS-04) — **build deferred (D4)**
  - **Status (2026-12-08):** Dockerfile **written**; build **not run** —
    `services/notification/main.go` is a 4-line comment-only stub with no `func main`.
    The task that implements Notification must build this image and add "build the Docker
    image" to its acceptance criteria.
  - Same structure as T1 but `EXPOSE 5001` with a comment.
  - `.dockerignore` at `services/notification/`.
  - Validation: human review against `architecture.md` §"Layout of a service" only.
    Recorded as deferred in the PR body and in the AI log.

- [x] **T5 - Local verification** (DS-05, DS-06)
  - Repeat T1, T2, T3 build / run / curl from a **clean** working tree; paste output.
  - **Deliberate-failure test for reproducibility:** create an untracked file the build
    would need (e.g. `web/.env.local` referenced by Vite, or a fake binary for Go).
    Rebuild from a checkout that excludes it: build must fail with "file not found" (or
    the file must be ignored by `.dockerignore` and not used). Remove it; build passes.
    Paste both outputs.
  - **No-secrets check** (filter out nginx base-image build recipe — the public
    `nginx_signing.rsa.pub` and `--build-deps` lines are in the upstream nginx:alpine
    image history, not in our layers):

    ```bash
    docker history --no-trunc metro-core      | grep -iE 'PASSWORD|SECRET|TOKEN|KEY' || echo "metro-core: no matches"
    docker history --no-trunc metro-ticketing | grep -iE 'PASSWORD|SECRET|TOKEN|KEY' || echo "metro-ticketing: no matches"
    docker history --no-trunc metro-web       | grep -iE 'PASSWORD|SECRET|TOKEN|KEY' \
      | grep -vE 'nginx_signing|KEY_SHA512|\.build-deps|apk add' \
      || echo "metro-web: no matches after filtering nginx base-image build recipe"
    docker run --rm metro-web sh -c 'env | grep -iE "SECRET|PASSWORD|TOKEN" || echo "no env secrets (expected)"'
Sizes: docker images --format 'table {{.Repository}}\t{{.Size}}' | grep -E 'metro-(core|ticketing|web)' — expected roughly 15–25 MB for Go services and 40–55 MB
for web; any image >100 MB flags a leak from the builder stage.

□ T6 - docs/AI_LOGS.md entry
Next LOG-NNN; summary table + detailed section per Guia_Reg_IA.md.

Evidence = commit SHA + local build/run/curl output +
convo_log_files/2026-12-08/LOG-NNN-independent-dockerfiles.md.

PR field / CI field: N/A — CI out of scope (D3); PR opened by human. Do not
reference commits/PRs/CI runs that do not exist (AGENTS.md §9.5).

Notes On Deferred Work
Notification image is written, not built. Its build verification moves to the
task that implements Notification; that task must add "build the Docker image" to its
acceptance criteria. Recorded in the PR body and in the AI log so nothing is claimed that
was not verified.

Splitting the CI pipeline to build these images is a separate issue (D3). Link that
issue from the PR description.

Services do not read new env vars today; Task 5 does not introduce env-var config (D5).
When a service starts reading new env vars that must differ per environment, its
Dockerfile changes in that same task.

Completion Criteria
All tasks checked (T4 as "written, review-only" — not built).

T5 outputs pasted in the PR: builds, runs, curls, deliberate-failure, docker history.

T4 human-review note recorded in the PR.

No secrets in any image; only the code's default config is relied on, no ENV set.

web/nginx.conf contains a working server {} block.

docs/AI_LOGS.md entry added.

.status updated by the human:
tasks:approved → implementation:in-progress → implementation:done → review:done.

PR opened by the human (AGENTS.md §8); the agent does not commit, push, or open the PR
unless explicitly asked.

Approval
Awaiting approver (not the code writer). See plan.md D1–D6 and AGENTS.md §7.

text

## What I fixed

1. **Removed the duplicate T4 block** — only the `[x]` version with the "Status (2026-12-08)" note remains.
2. **Checkbox syntax** — all `- [x ]` / `- [ x]` → `- [x]`. T6 stays `[ ]`.
3. **Closed the T5 code fence** — the ```` ``` ```` after the last `docker run` line. The file no longer swallows T6/Notes/Completion into the code block.
4. **Added the T5c Sizes sub-step** back inside T5.
5. **Fixed the T2 description** — it said "listen `80`" but the implemented version listens on `8080` internally. Updated to match reality.
6. **Encoding** — everything is now UTF-8. `·`, `→`, `—`, `§` are the correct characters, not mojibake.

## After you write this file

Confirm the encoding and structure:

```bash
file .ai/sdd/specs/009-independent-dockerfiles/tasks.md
grep -E '^- \[' .ai/sdd/specs/009-independent-dockerfiles/tasks.md
grep -c '^\`\`\`' .ai/sdd/specs/009-independent-dockerfiles/tasks.md