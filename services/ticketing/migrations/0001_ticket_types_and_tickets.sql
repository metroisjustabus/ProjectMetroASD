-- Spec 003 (FR10-FR12, NFR3). Ticket catalogue, passenger tickets and the purchase idempotency
-- keys. price_cents and code follow decisions D1/D2; purchase_requests follows D4.
-- An applied migration is never edited (AGENTS.md section 5.8).

CREATE TABLE ticket_types (
  id TEXT PRIMARY KEY,
  code TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  price_cents INTEGER NOT NULL CHECK (price_cents >= 0),
  validity_hours INTEGER NOT NULL CHECK (validity_hours > 0),
  max_journeys INTEGER CHECK (max_journeys IS NULL OR max_journeys > 0),
  line_restriction_id TEXT, -- logical id (Core), no FK (AGENTS.md section 3.1)
  conditions TEXT
);

CREATE TABLE passenger_tickets (
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL, -- logical id (Core), no FK
  ticket_type_id TEXT NOT NULL REFERENCES ticket_types(id),
  purchase_timestamp TEXT NOT NULL,
  valid_until TEXT NOT NULL,
  remaining_journeys INTEGER CHECK (remaining_journeys IS NULL OR remaining_journeys >= 0),
  status TEXT NOT NULL CHECK (status IN ('ACTIVE', 'EXPIRED'))
);

CREATE INDEX idx_passenger_tickets_user ON passenger_tickets(user_id);

CREATE TABLE purchase_requests (
  idempotency_key TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  request_hash TEXT NOT NULL,
  ticket_id TEXT NOT NULL REFERENCES passenger_tickets(id),
  created_at TEXT NOT NULL
);
