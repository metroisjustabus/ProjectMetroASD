# Plan - M3 CI for All Services

## Objective

Make the existing CI pipeline cover every Go service and produce a reproducible build, satisfying
the acceptance criteria of issue #17 (NFR8).

## Issue #17 Acceptance Criteria Mapping

| Acceptance criterion | Current state | Planned action |
|---|---|---|
| Triggered on GitFlow events and branches | Done on `develop` (PR #45): push to `develop`/`main`, PRs to `develop`/`main` | None; verify only |
| Built from a clean checkout | Core only; web install ignores the lock file | Matrix over all services; `npm ci` with lock file |
| A build/validation failure blocks the pipeline | Jobs fail, but merge is not blocked without branch protection | Matrix jobs gate `build-and-verify`; document required checks for an admin |
| Result visible on the pull request | Yes, for core | Every service appears as its own check |

## Proposed Decisions

1. Give Ticketing and Notification the same minimal structure as Core: `newRouter()` with
   `GET /health` returning `{"status":"ok"}`, and `main()` reading `PORT`.
2. Use a GitHub Actions matrix (`service: [core, ticketing, notification]`) for the Go quality
   and test steps instead of copying steps three times.
3. Keep job names stable where possible so existing checks keep working; matrix jobs will appear
   as `quality-go (core)`, etc.
4. Move the web lint into its own `quality-web` job so it does not run three times.
5. Fix the root `Dockerfile` web stage to use `package-lock.json` and `npm ci`.
6. Do not build the per-service Dockerfiles yet (task 5 owns them).

## Work Sequence

1. Add the minimal entry point and `/health` test to Ticketing, then Notification.
2. Add Gin to their `go.mod` and generate `go.sum` with `go mod tidy`.
3. Restructure the CI workflow into `quality-go` (matrix), `quality-web`, `tests` (matrix) and
   the unchanged `build-and-verify`.
4. Fix the Dockerfile web stage.
5. Validate locally in a `golang:1.23-alpine` container and with a local Docker build.
6. Record evidence and prepare the PR.

## Validation Plan

- gofmt, go vet and go test pass for all three services locally.
- A deliberate failing assertion in one service makes its job fail and blocks `build-and-verify`
  (checked locally; never committed).
- The Docker image builds from a clean checkout and the existing smoke checks still pass.

## Risks And Mitigations

- **Renamed CI checks:** if branch protection already requires `quality`/`tests` by name, the
  renamed matrix checks would not match. Mitigation: tell the admin which check names to require.
- **Conflict with task 5/6 (Rodrigo):** stay out of per-service Dockerfiles and compose files.
- **Scope creep:** the new entry points expose only `/health`.

## Exit Criteria

All issue #17 acceptance criteria are met or, for branch protection, documented for an admin.
