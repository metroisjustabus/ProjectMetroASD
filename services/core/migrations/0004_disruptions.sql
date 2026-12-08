-- FR7 / FR8 / MI-04: the Core records occurrences and the one governing each trip.
CREATE TABLE disruptions (
    id TEXT NOT NULL PRIMARY KEY,
    type TEXT NOT NULL CHECK (type IN ('DELAY', 'CANCELLATION', 'DIVERSION')),
    scope TEXT NOT NULL CHECK (scope IN ('LINE', 'STOP', 'TRIP', 'PERIOD')),
    line_id TEXT REFERENCES lines(id),
    stop_id TEXT REFERENCES stops(id),
    trip_instance_id TEXT REFERENCES trip_instances(id),
    start_time TEXT NOT NULL,
    end_time TEXT,
    status TEXT NOT NULL CHECK (status IN ('ACTIVE', 'RESOLVED')),
    description TEXT NOT NULL,
    first_stop_schedule_id TEXT REFERENCES stop_schedules(id),
    destination_line_id TEXT REFERENCES lines(id),
    omitted_stop_schedule_ids TEXT NOT NULL DEFAULT '[]',
    resolution_outcome TEXT CHECK (resolution_outcome IN ('AWAITING_RESUME', 'KEEP_OUTCOME')),
    resumed_at TEXT,
    CHECK (scope <> 'TRIP' OR trip_instance_id IS NOT NULL)
);

CREATE INDEX disruptions_by_trip ON disruptions (trip_instance_id);
ALTER TABLE trip_instances ADD COLUMN current_disruption_id TEXT REFERENCES disruptions(id);
