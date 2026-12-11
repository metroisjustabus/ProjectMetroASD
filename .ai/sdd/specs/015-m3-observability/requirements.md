# Requirements - Centralized Logs & Observability

## Traceability

| Spec requirement | Project requirement | Plan decision |
|---|---|---|
| OB-01 Structured Logs | NFR7 | D1, D4 |
| OB-02 Request Correlation | NFR7 | D2, D4 |
| OB-03 Deep Health Checks | NFR7 | D3 |
| OB-04 Documentation | NFR7 | — |

## Functional Requirements

### OB-01 - Structured Logs

- All `slog` output must be JSON.
- Every HTTP request must generate at least one log line with method, path, status, and duration.

### OB-02 - Request Correlation

- Middleware reads `X-Request-ID` from headers; if absent, generates a UUID.
- Sets `X-Request-ID` on the response.
- Adds the ID to the `slog` context so all logs for that request include it.

### OB-03 - Deep Health Checks

- `/health` must execute `db.PingContext(ctx)`.
- Returns 200 OK if DB is reachable; 503 Service Unavailable if not.

## Evidence Requirements

- Terminal output of JSON log with `request_id`.
- Terminal output of `503` from `/health` when DB is down.