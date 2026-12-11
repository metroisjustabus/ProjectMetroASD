# Design - Security Scan and k6 Load Test

## Files

| File | Purpose |
|---|---|
| `deploy/k6/purchase.js` | SL-02 |
| `deploy/k6/validation.js` | SL-03 |
| `deploy/k6/lib.js` | Shared helpers: CSRF token, sign-up, sign-in, headers |
| `deploy/k6/run.sh` | Runs both tests with `grafana/k6` in Docker on the compose network and prints the database checks |
| `docs/report/testes-seguranca-carga.md` | SL-01, SL-05 |

## Request path

k6 (Docker, compose network) → Caddy `https://caddy:8443` → Core → Ticketing. Every request sends
`Origin: https://localhost:8443` (the `AUTH_WEB_ORIGIN` of the local compose). TLS verification is
skipped for the local self-signed certificate only.

## Sessions

A k6 `setup()` signs in once and passes the session cookie and the CSRF token to all virtual users,
which set them as headers. That way all 20 requests belong to the same session, as a double-click or
a retry would.

## purchase.js

- `setup()`: `GET /api/auth/csrf` → sign up a passenger (random email and password) → sign in →
  `GET /api/ticketing/ticket-types` → pick the first type. One random `Idempotency-Key`.
- Scenario: `per-vu-iterations`, 20 VUs × 1 iteration, all starting together.
- Checks per response: status `200`/`201`, ticket `id` present.
- `teardown()`: `GET /api/ticketing/tickets/me` → exactly 1 ticket; all responses carried the same id.

## validation.js

- `setup()`: passenger buys one ticket (as above, its own key); staff signs in with
  `STAFF_EMAIL`/`STAFF_PASSWORD` from the environment; pick a trip of today from `GET /api/trips`;
  read the occupancy before. One random `Idempotency-Key`.
- Scenario: 20 VUs × 1 iteration, `POST /api/ticketing/validations` with `ticket_id` and
  `trip_instance_id`.
- Checks: status `200`/`201`, `status = ACCEPTED`, same validation id.
- `teardown()`: ticket journeys reduced by one (wallet); occupancy before + 1; validation history for
  the ticket has one row.

## Database check

`run.sh` counts the rows for the two keys in the Ticketing SQLite file inside its container
(`passenger_tickets`, `ticket_validations`), read-only. This is the evidence that does not depend on
the API.

## Report

Tool versions, commands, findings table with decisions (D4, D5), k6 summary (codes, p50/p95/max),
database counts, limits (single machine, local stack, demo scale, self-signed TLS).
