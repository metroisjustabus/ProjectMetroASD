# Issue #17 — CI for all services (plan task 2, NFR8)

**Spec:** `.ai/sdd/specs/010-m3-ci-all-services/` · **Log:** LOG-033 · **Branch:** `feature/M3-ci-all-services`

## What the issue asked for

CI only checked the Core service. Every service must be formatted, vetted, tested and built on
each push/PR, and the Docker build must be reproducible.

## What was done

- `.github/workflows/ci-docker.yml` runs the same jobs for `core`, `ticketing` and `notification`
  (matrix):
  - `quality-go` — `gofmt` and `go vet`
  - `quality-web` — `npm ci`, lint and web tests
  - `tests` — `go test -race`
  - `build-and-verify` — builds the image and checks `/health`; runs only if all the above pass
    (`integration-broker` is added to this list by #31).
- Root `Dockerfile` copies `web/package-lock.json` and uses `npm ci` (same versions every build).
- `services/notification` got a minimal `main.go` with `GET /health` so CI has something to check.

## What the team needs to know

- **A new service only needs to be added to the matrix** (`service: [...]`) to get all checks.
- **Branch protection on `develop`/`main` is off**, so a red CI does not block merging. An admin
  must make the CI checks required.
- Every merge into `develop` deploys to the dev environment.
