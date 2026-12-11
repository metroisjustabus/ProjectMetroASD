# Design - Centralized Logs & Observability

## Traceability

Task 30 · M3 · NFR7.

## Design Summary

We will add a `middleware` package to each service that wraps the Gin router. It injects a `X-Request-ID` into the context. We will configure `slog` to output JSON to `os.Stdout`.

## Components And Interfaces

- `internal/api/middleware.go` (in each service):
  - `RequestIDMiddleware()`: checks `X-Request-ID` header, generates `uuid.NewString()` if missing, sets it in the Gin context.
  - `LoggerMiddleware()`: logs the start and end of the request using `slog`, including the `request_id`.
- `main.go` (in each service):
  - Initializes `slog.New(slog.NewJSONHandler(os.Stdout, nil))`.
  - Updates `/health` handler to use `db.PingContext()`.

## Data

No schema changes.

## Failure Handling

- If `uuid` generation fails (extremely unlikely), fall back to a random string or omit.
- If `db.PingContext` fails, log an ERROR and return 503.

## Files Expected To Change

- `services/core/internal/api/middleware.go` (new)
- `services/core/internal/api/router.go`
- `services/core/main.go`
- `services/ticketing/internal/api/middleware.go`
- `services/ticketing/main.go`
- `services/notification/internal/api/middleware.go`
- `services/notification/main.go`
- `docs/architecture.md`