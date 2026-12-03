-- Spec 005 (FR15-FR17, AM-06, AM-07). One row per trip instance; current_occupancy stores the
-- clamped value and is recomputed from ACCEPTED validations in the same transaction (NFR3).

CREATE TABLE trip_occupancy (
  id TEXT PRIMARY KEY,
  trip_instance_id TEXT NOT NULL UNIQUE, -- logical id (Core), decision D13
  current_occupancy INTEGER NOT NULL DEFAULT 0 CHECK (current_occupancy >= 0),
  max_capacity INTEGER NOT NULL CHECK (max_capacity > 0), -- decision D14
  status TEXT NOT NULL CHECK (status IN ('LOW', 'MEDIUM', 'FULL')),
  manual_adjustment INTEGER NOT NULL DEFAULT 0,
  updated_at TEXT NOT NULL
);
