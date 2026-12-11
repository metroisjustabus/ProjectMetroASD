# Plan - Centralized Logs & Observability

## Objective

Unify logging and health checks across all Go services to satisfy NFR7, enabling easier debugging and failure detection.

## Proposed Decisions

| ID | Question | Recommendation |
|---|---|---|
| D1 | Logging format | JSON structured logs using Go's standard `log/slog` package. |
| D2 | Request Correlation | Create an HTTP middleware that extracts `X-Request-ID` or generates a new UUIDv4, adding it to the request context and logging it. |
| D3 | Health check depth | `/health` should ping the SQLite database. If the DB is down, return `503`. |
| D4 | Shared code vs. duplication | Duplicate the small logger/middleware code in each service (per `AGENTS.md` §3: "small shared helpers are copied into each service rather than shared"). |

## Work Sequence

1. Implement `slog` and middleware in `services/core`.
2. Update `services/ticketing` middleware (ensure `request_id` is logged).
3. Update `services/notification` middleware (ensure `request_id` is logged).
4. Document the approach in `docs/architecture.md`.

## Validation Plan

- Run `go test -race ./...` in all three services.
- Start Core locally (`go run .`), make a request with `curl -H "X-Request-ID: test-123" localhost:5000/api/hello`, and verify the log output is JSON and contains `"request_id":"test-123"`.
- Make a request without the header and verify a UUID is generated.
- Temporarily break the DB path in Core and verify `/health` returns 503.

## Evidence To Retain

- Terminal output showing JSON logs and `/health` returning 503 when broken.
- `docs/architecture.md` update.
- PR and AI Log entry (LOG-045 or next available).