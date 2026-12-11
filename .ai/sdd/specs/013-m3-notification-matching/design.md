# Design - M3 Notification Matching and Deduplication

## Traceability

MAT-01 to MAT-07.

## Schema (migration 0002)

```sql
CREATE TABLE notifications (
  id                TEXT PRIMARY KEY,
  user_id           TEXT NOT NULL,           -- logical id (Core)
  disruption_id     TEXT NOT NULL,           -- logical id (Core)
  title             TEXT NOT NULL,
  message           TEXT NOT NULL,
  deduplication_key TEXT NOT NULL UNIQUE,    -- <user_id>:<disruption_id>:<type> (AGENTS.md 4.5)
  channel           TEXT NOT NULL CHECK (channel IN ('IN_APP','EMAIL')),
  status            TEXT NOT NULL CHECK (status IN ('PENDING','SENT','READ')),
  created_at        TEXT NOT NULL
);
CREATE INDEX notifications_by_user ON notifications (user_id, created_at);

CREATE TABLE processed_events (             -- open question 1
  event_id     TEXT PRIMARY KEY,
  event_type   TEXT NOT NULL,
  processed_at TEXT NOT NULL
);
```

## Flow (one event)

```
consumer → ParseEnvelope → Matcher.Handle(env)
  ticket event      → store.MarkProcessed(event_id) → ack
  disruption event  → decode payload (strict, contract fields)
                    → store.FindSubscribers(line, stops, template, instance)   -- distinct user ids
                    → for each user: prefs := store.GetPreferences; skip if !prefs.Wants(type)
                    → build notification (title, message, key, channel)
                    → store.SaveEventNotifications(event_id, type, notifications)  -- one tx:
                          INSERT processed_events (conflict → already done, return)
                          INSERT notifications ... ON CONFLICT(deduplication_key) DO NOTHING
                    → for each newly stored: deliver (in-app: nothing; email: log) → status SENT
```

Delivery happens after the commit, so a crash between commit and delivery leaves `PENDING` rows
that #32 will resend; nothing is lost and nothing is duplicated.

## Code Layout

| Path | Content |
|---|---|
| `internal/domain/notification.go` | types, dedup key, title/message builders, payload structs |
| `internal/domain/matching.go` | pure `Affected(subs, prefs, event)` helpers |
| `internal/store/notifications.go` | `FindSubscribers`, `SaveEventNotifications`, `MarkSent`, `ListNotifications` |
| `internal/consumer/` or new `internal/matcher/` | `Matcher` implementing `consumer.Handler` |
| `internal/api/notifications.go` | `GET /api/notifications` (if approved) |
| `main.go` | use the `Matcher` instead of `LogHandler` |
