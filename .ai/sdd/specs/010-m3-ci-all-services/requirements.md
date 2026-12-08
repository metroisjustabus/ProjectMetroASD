# Requirements - M3 CI for All Services

## Traceability

- GitHub issue: #17
- Plano_Tarefas task ID: 2
- Project requirements: NFR8 (automated build and tests), NFR7 (health endpoint)

## Functional Requirements

### CI-01 - Compilable service entry points

Ticketing and Notification shall each compile to a runnable program that serves `GET /health`.

**Acceptance criteria**

- `go build ./...` succeeds in `services/ticketing` and `services/notification`.
- `GET /health` returns HTTP 200 with JSON `{"status":"ok"}`.
- The port is read from `PORT`, with a default when unset.
- No other endpoint, database, broker or authentication code is added.

### CI-02 - Health unit tests

Each new entry point shall have a unit test for `GET /health`.

**Acceptance criteria**

- The test uses only `testing`, `net/http/httptest` and the standard library (as in spec 002).
- The test runs without Docker, a database, RabbitMQ or network access.

### CI-03 - Quality checks for every Go service

CI shall run gofmt and go vet for every Go service in `services/`.

**Acceptance criteria**

- Each service appears as a separate check on the pull request.
- An unformatted file or a vet error in any service fails its check.

### CI-04 - Tests for every Go service

CI shall run `go test ./...` for every Go service.

**Acceptance criteria**

- A failing test in any service fails its check.
- `build-and-verify` runs only if every quality and test check passes.

### CI-05 - Reproducible web build

The Docker build shall install web dependencies exactly as recorded in `web/package-lock.json`.

**Acceptance criteria**

- The `Dockerfile` copies `web/package-lock.json` and runs `npm ci`.
- The image builds from a clean checkout and the existing smoke checks pass.

### CI-06 - Blocking merges (documented)

The PR shall document the branch-protection setting needed to block merges on failing checks.

**Acceptance criteria**

- The PR description lists the exact check names to mark as required on `develop` and `main`.

## Non-functional Constraints

- No new language, framework, test framework or dependency beyond Gin (already used by Core).
- Go 1.23 and Node 20, as today (AGENTS.md section 2).
- Triggers stay as on `develop` after PR #45.
- Per-service Dockerfiles and compose files are not changed.

## Evidence Requirements

- Local validation output, CI run URL, commit SHA and PR link.
- AI log entry in `docs/AI_LOGS.md`.
