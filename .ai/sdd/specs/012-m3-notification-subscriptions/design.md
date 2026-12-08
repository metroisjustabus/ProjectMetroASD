# Design - M3 Subscriptions and Notification Preferences

## Traceability

SUB-01 to SUB-07; FR18, FR19, AM-13, MI-07.

## Layout (mirrors Ticketing)

| Path | Content |
|---|---|
| `services/notification/migrations/` | `0001_subscriptions_and_preferences.sql`, `embed.go` |
| `internal/store/` | `db.go` (open, pragmas, migrate), `subscriptions.go`, `preferences.go`, tests |
| `internal/domain/` | `subscription.go` (target types, validation), `preferences.go` (defaults, `Wants(type)`), tests |
| `internal/api/` | `router.go`, `auth.go`, `middleware.go`, `subscriptions.go`, `preferences.go`, tests |
| `main.go` | opens the store, builds the router, starts the consumer (spec 011) |

## Schema (migration 0001), assuming option (a) of open question 1

```sql
CREATE TABLE subscriptions (
  id          TEXT PRIMARY KEY,
  user_id     TEXT NOT NULL,              -- logical id (Core), no FK
  target_type TEXT NOT NULL CHECK (target_type IN ('LINE','STOP','TRIP_TEMPLATE','TRIP_INSTANCE')),
  target_id   TEXT NOT NULL,              -- logical id (Core), no FK
  created_at  TEXT NOT NULL,
  is_active   INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0,1)),  -- MI-07
  removed_at  TEXT
);
CREATE UNIQUE INDEX subscriptions_one_active
  ON subscriptions (user_id, target_type, target_id) WHERE is_active = 1;
CREATE INDEX subscriptions_target ON subscriptions (target_type, target_id) WHERE is_active = 1;

CREATE TABLE notification_preferences (
  id                   TEXT PRIMARY KEY,
  user_id              TEXT NOT NULL UNIQUE,
  notify_delays        INTEGER NOT NULL CHECK (notify_delays IN (0,1)),
  notify_cancellations INTEGER NOT NULL CHECK (notify_cancellations IN (0,1)),
  notify_diversions    INTEGER NOT NULL CHECK (notify_diversions IN (0,1)),
  channel              TEXT NOT NULL CHECK (channel IN ('IN_APP','EMAIL'))
);
```

The `subscriptions_target` index serves #28 (find subscribers of a line/stop/trip).

## Behaviour

- **Create:** insert; on the partial UNIQUE index violation, read and return the existing active
  row with 200. Done in one transaction, so two concurrent identical requests store one row.
- **Change:** `UPDATE ... WHERE id = ? AND user_id = ? AND is_active = 1`; 0 rows → 404. If the new
  target duplicates another active subscription of the same user → 409 `duplicate_subscription`.
- **Remove:** `UPDATE ... SET is_active = 0, removed_at = now WHERE id = ? AND user_id = ? AND
  is_active = 1`; 0 rows → 404. A removed target can be subscribed again (new row).
- **Preferences upsert:** `INSERT ... ON CONFLICT(user_id) DO UPDATE`.

## JSON

Subscription: `{"id", "target_type", "target_id", "created_at"}`. Preferences:
`{"notify_delays", "notify_cancellations", "notify_diversions", "channel", "is_default"}`
(`is_default` true when nothing was saved yet). `user_id` is never returned or accepted.

## Configuration

`DB_PATH` (default `notification.db`), `JWT_SECRET` (missing → protected endpoints answer 401,
as in Ticketing), `PORT`, `RABBITMQ_URL`. Local compose gets a `notification-data` volume.

## Dependencies (new to this module, already used by Ticketing)

`modernc.org/sqlite`, `github.com/golang-jwt/jwt/v5`, `github.com/google/uuid`, same versions as
Ticketing.

## Files Expected To Change

The paths above, `contracts/openapi/notification.yaml`, `deploy/docker-compose.local.yml`,
`deploy/.env.example`, `services/notification/Dockerfile` (data dir), docs and AI log.
