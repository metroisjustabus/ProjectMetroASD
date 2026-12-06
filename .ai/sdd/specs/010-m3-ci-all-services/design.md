# Design - M3 CI for All Services

## Traceability

- Requirements: CI-01 to CI-06
- Project requirements: NFR8, NFR7
- GitHub issue: #17

## Service Entry Points (CI-01, CI-02)

`services/ticketing/main.go` and `services/notification/main.go` follow the Core pattern from
spec 002:

```go
func newRouter() *gin.Engine {
    router := gin.Default()
    router.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"status": "ok"})
    })
    return router
}

func main() {
    port := os.Getenv("PORT")
    if port == "" {
        port = "<default>"
    }
    _ = newRouter().Run(":" + port)
}
```

- Default ports: Ticketing `8081`, Notification `8082` (Core keeps its current default).
- The existing package comment at the top of each `main.go` is kept.
- `main_test.go` in each service copies Core's `TestHealthEndpoint`.
- `go.mod` gets `require github.com/gin-gonic/gin v1.10.0` (same version as Core); `go.sum` is
  generated with `go mod tidy`.

## CI Workflow (CI-03, CI-04)

`.github/workflows/ci-docker.yml` becomes:

| Job | Runs | Needs |
|---|---|---|
| `quality-go` | matrix `service: [core, ticketing, notification]`: gofmt check, `go vet ./...` | — |
| `quality-web` | `npm ci`, `npm run lint` in `web/` | — |
| `tests` | matrix `service: [core, ticketing, notification]`: `go test ./...` | — |
| `build-and-verify` | unchanged | `quality-go`, `quality-web`, `tests` |

- Matrix jobs use `working-directory: services/${{ matrix.service }}` and
  `cache-dependency-path: services/${{ matrix.service }}/go.sum`.
- `fail-fast: false`, so one failing service does not hide the results of the others.
- A job that `needs` a matrix job waits for all of its entries and is skipped if any fails.
- Triggers are not changed.

## Dockerfile (CI-05)

Web stage changes from:

```dockerfile
COPY web/package.json ./package.json
RUN npm install
```

to:

```dockerfile
COPY web/package.json web/package-lock.json ./
RUN npm ci
```

Nothing else in the `Dockerfile` changes.

## Branch Protection (CI-06)

Required checks to list in the PR for `develop` and `main`:
`quality-go (core)`, `quality-go (ticketing)`, `quality-go (notification)`, `quality-web`,
`tests (core)`, `tests (ticketing)`, `tests (notification)`, `build-and-verify`.

## Files Expected To Change

- `services/ticketing/main.go`, `main_test.go`, `go.mod`, `go.sum` (new)
- `services/notification/main.go`, `main_test.go`, `go.mod`, `go.sum` (new)
- `.github/workflows/ci-docker.yml`
- `Dockerfile`
- `docs/AI_LOGS.md`, `docs/planning/Plano_Tarefas.md` (status), `docs/architecture.md` (the
  "Current state" row saying ticketing and notification are not built by CI)

## Validation

1. In `golang:1.23-alpine`, for each service: `gofmt -l .`, `go vet ./...`, `go test ./...`.
2. Temporarily break one assertion, confirm a non-zero exit, revert before staging.
3. `docker build` the root image and run the existing smoke checks.
4. After push: confirm all eight checks appear on the PR and pass.

## Risks

- `go mod tidy` needs network access to the Go module proxy; it runs inside the container.
- Changing check names: see CI-06.
