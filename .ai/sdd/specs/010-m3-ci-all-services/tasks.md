# Tasks - M3 CI for All Services

## Implementation Order

Branch `feature/M3-ci-all-services` from `origin/develop` at `b589f71`.

## Task Checklist

- [x] **T1 - Ticketing entry point and test** (CI-01, CI-02)
  - `main.go` with `newRouter()` and `GET /health`; `main_test.go`; Gin in `go.mod`; `go.sum`.
  - Validation: gofmt, vet and test pass in `services/ticketing`.

- [x] **T2 - Notification entry point and test** (CI-01, CI-02)
  - Same as T1 in `services/notification`.
  - Validation: gofmt, vet and test pass in `services/notification`.

- [x] **T3 - CI matrix** (CI-03, CI-04)
  - Split `quality` into `quality-go` (matrix) and `quality-web`; make `tests` a matrix.
  - `build-and-verify` needs all three jobs.
  - Validation: YAML is valid; job graph matches the design.

- [x] **T4 - Reproducible web install** (CI-05)
  - Copy `package-lock.json` and use `npm ci` in the `Dockerfile`.
  - Validation: local `docker build` succeeds; smoke checks for `/health`, `/api/hello` and `/` pass.

- [x] **T5 - Failure path** (CI-03, CI-04)
  - Temporarily break one assertion; confirm non-zero exit; revert before staging.

- [x] **T6 - Docs and evidence** (CI-06, NFR8)
  - Update the "Current state" table in `docs/architecture.md`.
  - Add the `LOG-NNN` entry in `docs/AI_LOGS.md`.
  - Prepare the PR description with the required check names for branch protection.
  - Do not commit or push until the human explicitly asks.

## Local Validation Evidence (2026-12-03)

- `gofmt -l .`, `go vet ./...`, `go test ./...` passed for ticketing and notification in `golang:1.23-alpine`; core vet and test passed (local gofmt flags core only because of CRLF from `core.autocrlf=true`; the repository stores LF).
- Workflow YAML parsed; `build-and-verify` needs `quality-go`, `quality-web`, `tests`.
- Root image built; `/health`, `/api/hello` and `/` responded.
- Controlled failure in `services/notification/main_test.go` gave `FAIL`; reverted, test passes again.
- T6: docs and AI log updated; commit, push and PR pending the human's request.

## Completion Criteria

- All tasks checked, local validation recorded, CI green on the PR.
- Spec moves to `implementation:done`; `review:done` only after an independent review.

## Amendment (2026-12-06, approved by the human in conversation)

While this branch was unsubmitted, `develop` received the Ticketing implementation (PRs #50–#52,
specs 003–005). Changes to this spec:

- **Renumbered** from `003-m3-ci-all-services` to `010-m3-ci-all-services`: 003 is used on
  `develop` and 006–009 on other branches. AI log entry renumbered LOG-020 → LOG-033.
- **T1 superseded:** `services/ticketing` already has a real `main.go`, `main_test.go`, `go.mod`
  and `go.sum` on `develop`; the `/health` stub from T1 was dropped in favour of them.
- **T3 adjusted:** `develop` had added ticketing as copied steps in `quality`/`tests`; these are
  replaced by the matrix. Tests run with `go test -race ./...` for every service (ticketing
  already required `-race` for its concurrency tests).
- **Branch protection checked** via the GitHub API: `develop` and `main` are not protected.
- **Re-validation after the update (2026-12-06):** in `golang:1.23`, gofmt (on LF copies), `go vet`
  and `go test -race ./...` passed for core, ticketing (all 6 packages) and notification; workflow
  YAML parsed with the expected job graph; root image built and `/health`, `/api/hello` and `/`
  responded.

## Closure review (2026-12-10, issue #94)

- All tasks checked. PR #57 merged into `develop` on 2026-12-08 (merge commit `09ea7c5`). AI log LOG-033.
- CI on `develop`: run [48634048978](https://github.com/metroisjustabus/ProjectMetroASD/actions/runs/48634048978) (2026-12-10) green in all 12 jobs: `quality-go`, `tests` and `integration-broker` for core, ticketing and notification; `quality-web`; `build-and-verify`; `deploy-dev`.
- Re-run on `develop` at `72531f6`, in Docker (`golang:1.23`): `gofmt`, `go vet` (with and without `-tags=integration`) and `go test -race -count=1 ./...` pass in core, ticketing and notification. Integration tests (`-tags=integration -p 1`) pass against RabbitMQ 4.1 (`rabbitmq:4.1-management`).
- T6: the "Current state" table in `docs/architecture.md` and LOG-033 were updated in the PR. Branch protection needs repository admin rights and is still not set (team item).
- Status moved to `implementation:done`. `review:done` waits for an independent human review.
