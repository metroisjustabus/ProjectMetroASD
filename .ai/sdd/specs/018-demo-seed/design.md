# Design

## Core (`services/core/internal/store/stop_schedule_seed.go`)

`(*Store).SeedStopSchedules(ctx)` runs in one transaction:
1. Read each line's stops (`line_stops` ordered by `sequence_order`) and compute the outbound minute
   of each stop: +2 per stop, +3 when arriving at Ceira … Serpins (`STOP_19`…`STOP_33`, docs/seed/01).
2. Read trip instances with no `stop_schedules` row (date, template departure, direction, line).
3. Insert one row per stop with `id = seedID("stop-schedule", trip, stop)`; `ON CONFLICT DO NOTHING`.

`main.go` calls it right after `SeedNetwork` (not in the demo database, which keeps its own rows).

## Script (`deploy/seed-demo.py`)

- Base URL `https://${PUBLIC_HOST:-localhost}:8443`; reads `--env-file` (default `deploy/.env`) for
  `AUTH_STAFF_EMAIL`, `AUTH_STAFF_PASSWORD`, `JWT_SECRET`; the local Caddy CA is not trusted, so TLS
  verification is off only for `localhost` unless `--insecure` is given.
- Core calls use the cookie session + `X-CSRF-Token` + `Origin`, like the WebApp.
- Ticketing occupancy (`PUT /api/occupancy/{id}/adjustment`, staff) is not exposed through Core;
  the script signs a short-lived staff JWT with `JWT_SECRET` (same claims the Core uses) and calls
  `http://localhost:5001` (`--ticketing-url`).
- Disruptions already present (409) and an existing passenger are treated as done.
