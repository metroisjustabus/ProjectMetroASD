-- Spec 012 (FR18, FR19). Tables 15 and 16 of docs/planning/Dados_Seed.md.
-- user_id and target_id are logical ids owned by Core: no foreign key (AGENTS.md section 3.1).
-- is_active / removed_at: approved addition so a subscription is never hard-deleted (MI-07).

CREATE TABLE subscriptions (
  id          TEXT PRIMARY KEY,
  user_id     TEXT NOT NULL,
  target_type TEXT NOT NULL CHECK (target_type IN ('LINE', 'STOP', 'TRIP_TEMPLATE', 'TRIP_INSTANCE')),
  target_id   TEXT NOT NULL,
  created_at  TEXT NOT NULL,
  is_active   INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
  removed_at  TEXT,
  CHECK ((is_active = 1 AND removed_at IS NULL) OR (is_active = 0 AND removed_at IS NOT NULL))
);

-- At most one active subscription per user and target (spec 012, decision 3).
CREATE UNIQUE INDEX subscriptions_one_active
  ON subscriptions (user_id, target_type, target_id) WHERE is_active = 1;

-- Finds the subscribers of a line / stop / trip when an event arrives (#28).
CREATE INDEX subscriptions_by_target
  ON subscriptions (target_type, target_id) WHERE is_active = 1;

CREATE TABLE notification_preferences (
  id                   TEXT PRIMARY KEY,
  user_id              TEXT NOT NULL UNIQUE,
  notify_delays        INTEGER NOT NULL CHECK (notify_delays IN (0, 1)),
  notify_cancellations INTEGER NOT NULL CHECK (notify_cancellations IN (0, 1)),
  notify_diversions    INTEGER NOT NULL CHECK (notify_diversions IN (0, 1)),
  channel              TEXT NOT NULL CHECK (channel IN ('IN_APP', 'EMAIL'))
);
