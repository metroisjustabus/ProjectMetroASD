# M3 CI for All Services

## Source

- GitHub issue: #17 ([Task 02][NFR8] Implementar pipeline CI (build automático))
- Plano_Tarefas task ID: 2
- Milestone: M2.1 (CI & Testes), reopened during M3
- Requirements: NFR8
- Owner: Sofia
- Priority: High

## Problem

The CI pipeline (`.github/workflows/ci-docker.yml`) was built when the repository had a single
backend. After the repository was reorganised into `services/core`, `services/ticketing` and
`services/notification` (commit `219e0be`), CI still checks only `services/core`:

- `services/ticketing` and `services/notification` are not formatted, vetted, tested or built.
  Their `main.go` files contain only a package comment and do not compile.
- The root `Dockerfile` copies only `web/package.json` and runs `npm install`, so the web build
  ignores `web/package-lock.json` and is not reproducible from a clean checkout.
- A failing check is shown on the pull request, but merging is only blocked if branch
  protection requires the CI checks.

Already resolved on `develop` (PR #45, commit `20e5e4a`): CI also runs on pull requests to `main`.

## Intended Outcome

Every Go service is checked by CI on every pull request and push defined by GitFlow, the build is
reproducible from a clean checkout, and a failure in any service blocks the pipeline.

## Candidate Scope

- A minimal compilable entry point with `GET /health` for Ticketing and Notification (NFR7).
- A unit test for each new `/health` endpoint.
- A CI matrix that runs gofmt, go vet and go test for every Go service.
- A reproducible web install in the root `Dockerfile` (`package-lock.json` + `npm ci`).
- Documentation of the branch-protection setting required for blocking merges.

## Non-goals

- Splitting the Docker image into one image per service (Plano_Tarefas task 5, Rodrigo).
- Fixing `deploy/docker-compose.*.yml` (task 6, Rodrigo).
- Any business endpoint, database, broker or authentication code.
- Changing the CD workflow.
- SonarQube (deferred in spec 001).

## Open Questions For Planning

- Who has admin rights to enable required status checks on `develop` and `main`?
- Should the per-service `Dockerfile`s also be built by CI now, or wait for task 5?

## Dependencies

- `develop` at `b589f71` or later (includes PR #45).
- Human approval of the SDD plan, requirements, design and tasks before implementation.
