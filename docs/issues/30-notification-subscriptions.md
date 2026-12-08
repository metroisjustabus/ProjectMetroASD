# Issue #30 — Subscriptions and notification preferences (plan task 27, FR18, FR19)

**Spec:** `.ai/sdd/specs/012-m3-notification-subscriptions/` · **Log:** LOG-035 · **Branch:** `feature/M3-notification-subscriptions`

## What the issue asked for

Let a passenger follow lines, stops or trips and choose which disruption types they want to be
notified about and how.

## What was done

**Endpoints** in the Notification service (port 8082), all requiring a `PASSENGER` JWT:

| Method | Path | What it does |
|---|---|---|
| `GET` | `/api/subscriptions` | list my active subscriptions |
| `POST` | `/api/subscriptions` | follow a `LINE`, `STOP`, `TRIP_TEMPLATE` or `TRIP_INSTANCE` (repeat = same result) |
| `PUT` | `/api/subscriptions/:id` | change a subscription |
| `DELETE` | `/api/subscriptions/:id` | stop following (sets `is_active = 0`, `removed_at`; nothing is hard-deleted, MI-07) |
| `GET` | `/api/preferences` | my preferences (default: everything on, `IN_APP`) |
| `PUT` | `/api/preferences` | change delays / cancellations / diversions on-off and channel |

- The user id always comes from the JWT. Another passenger's subscription returns `404`, so its
  existence is not revealed.
- Own SQLite database with versioned migrations (`services/notification/migrations/`).
- OpenAPI contract: `contracts/openapi/notification.yaml`.

## What the team needs to know

- **JWT:** HS256 with `JWT_SECRET` (decision D3, spec 003). Core login (task 15) still has to
  issue these tokens.
- **AGENTS.md §3.2 now allows the Web App to call Notification over REST.**
- **Web App:** there is no CORS / Vite proxy for Notification yet. Follow the same pattern as
  `/ticketing` (PR #53).
- Notification does not check with Core that the followed line/stop exists (no cross-service call).
