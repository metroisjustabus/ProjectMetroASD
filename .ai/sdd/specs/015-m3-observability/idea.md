# Centralized Logs & Observability

## Source

- Task plan ID: Task 30 — M3 (Ops & Infra)
- Issue: #30
- Milestone: M3
- Requirements: NFR7 (observability), NFR2 (failure handling)
- Owner: Rodrigo Rodrigues
- Priority: Alta

## Problem

While the services have basic `/health` endpoints and some use `slog`, there is no standardized approach across the system. 
1. The Core backend currently uses default Gin logging, which is unstructured text. 
2. `/health` endpoints blindly return `{"status":"ok"}` without checking if the database or broker is actually reachable (except for Notification).
3. There is no way to correlate a single request across multiple services (no `request_id`).

## Intended Outcome

- All Go services use `slog` for structured JSON logging.
- A middleware generates a `request_id` (UUID) for every incoming HTTP request and adds it to the log context. If the request already has a `X-Request-ID` header, it reuses it.
- `/health` endpoints verify critical dependencies (e.g., `db.Ping()`) and return `503 Service Unavailable` if they fail.
- The logging and health check strategy is documented in `docs/architecture.md`.

## Candidate Scope

- `services/core`: add `slog`, `request_id` middleware, DB health check.
- `services/ticketing`: ensure `request_id` middleware is added and DB health check is robust.
- `services/notification`: ensure `request_id` middleware is added.
- `docs/architecture.md`: add an "Observability" section.

## Non-goals

- Setting up a full OpenTelemetry/Jaeger tracing stack (this is just structured logs and correlation IDs).
- Modifying the Dockerfiles (Docker health checks are already done in Task 5).