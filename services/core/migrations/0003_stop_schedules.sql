-- FR4 / FR6: persist each scheduled stop occurrence on a dated trip.
CREATE TABLE stop_schedules (
    id TEXT NOT NULL PRIMARY KEY,
    trip_instance_id TEXT NOT NULL REFERENCES trip_instances(id),
    stop_id TEXT NOT NULL REFERENCES stops(id),
    sequence_order INTEGER NOT NULL CHECK (sequence_order >= 1),
    scheduled_arrival TEXT NOT NULL,
    scheduled_departure TEXT NOT NULL,
    estimated_arrival TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'SERVED' CHECK (status IN ('SERVED', 'SKIPPED', 'NOT_SERVED')),
    UNIQUE (trip_instance_id, sequence_order)
);
