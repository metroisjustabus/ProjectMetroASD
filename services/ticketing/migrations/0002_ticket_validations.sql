-- Spec 004 (FR13, NFR3, AM-04, AM-05). Validations with the idempotency key enforced by UNIQUE
-- (AGENTS.md section 4.2) and the cache of trips confirmed by Core (decision D11, NFR2).

CREATE TABLE ticket_validations (
  id TEXT PRIMARY KEY,
  ticket_id TEXT NOT NULL REFERENCES passenger_tickets(id),
  trip_instance_id TEXT NOT NULL, -- logical id (Core), no FK
  stop_id TEXT, -- logical id (Core), decision D12
  validation_timestamp TEXT NOT NULL,
  idempotency_key TEXT NOT NULL UNIQUE,
  request_hash TEXT NOT NULL, -- same key + different payload -> 409 (AGENTS.md section 4.1)
  remaining_journeys_after INTEGER, -- TV-03: replay returns the original response; NULL = unlimited
  status TEXT NOT NULL CHECK (status IN ('ACCEPTED', 'REJECTED', 'DUPLICATE'))
);

CREATE INDEX idx_validations_ticket_trip ON ticket_validations(ticket_id, trip_instance_id);
CREATE INDEX idx_validations_trip ON ticket_validations(trip_instance_id);

CREATE TABLE known_trips (
  trip_instance_id TEXT PRIMARY KEY,
  confirmed_at TEXT NOT NULL
);
