-- Spec 013 (FR20, AM-12, AM-15, MI-06). Table 17 of docs/planning/Dados_Seed.md plus the approved
-- processed_events table. user_id and disruption_id are logical ids owned by Core: no foreign key.

CREATE TABLE notifications (
  id                TEXT PRIMARY KEY,
  user_id           TEXT NOT NULL,
  disruption_id     TEXT NOT NULL,
  title             TEXT NOT NULL,
  message           TEXT NOT NULL,
  -- <user_id>:<disruption_id>:<type>; at most one notification per user + disruption + type
  -- (AM-12, AGENTS.md section 4.5).
  deduplication_key TEXT NOT NULL UNIQUE,
  channel           TEXT NOT NULL CHECK (channel IN ('IN_APP', 'EMAIL')),
  status            TEXT NOT NULL CHECK (status IN ('PENDING', 'SENT', 'READ')),
  created_at        TEXT NOT NULL
);

CREATE INDEX notifications_by_user ON notifications (user_id, created_at);

-- Events already handled, by event_id: a redelivered event has no effect (AM-15, AGENTS.md
-- section 4.4). Written in the same transaction as the event's notifications.
CREATE TABLE processed_events (
  event_id     TEXT PRIMARY KEY,
  event_type   TEXT NOT NULL,
  processed_at TEXT NOT NULL
);
