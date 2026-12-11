-- FR2 / NFR4: network and calendar data owned by the Core.
CREATE TABLE lines (
    id TEXT NOT NULL PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    color TEXT NOT NULL,
    is_active INTEGER NOT NULL CHECK (is_active IN (0, 1))
);

CREATE TABLE stops (
    id TEXT NOT NULL PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    latitude REAL,
    longitude REAL,
    zone TEXT NOT NULL
);

CREATE TABLE line_stops (
    id TEXT NOT NULL PRIMARY KEY,
    line_id TEXT NOT NULL REFERENCES lines(id),
    stop_id TEXT NOT NULL REFERENCES stops(id),
    sequence_order INTEGER NOT NULL CHECK (sequence_order >= 1),
    distance_km REAL CHECK (distance_km >= 0),
    UNIQUE (line_id, sequence_order)
);
CREATE INDEX line_stops_by_stop ON line_stops (stop_id);

CREATE TABLE day_types (
    id TEXT NOT NULL PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL
);

CREATE TABLE day_type_exceptions (
    id TEXT NOT NULL PRIMARY KEY,
    date TEXT NOT NULL UNIQUE,
    day_type_id TEXT NOT NULL REFERENCES day_types(id),
    reason TEXT NOT NULL
);

CREATE TABLE trip_templates (
    id TEXT NOT NULL PRIMARY KEY,
    line_id TEXT NOT NULL REFERENCES lines(id),
    day_type_id TEXT NOT NULL REFERENCES day_types(id),
    departure_time TEXT NOT NULL,
    direction TEXT NOT NULL CHECK (direction IN ('OUTBOUND', 'INBOUND')),
    max_capacity INTEGER NOT NULL CHECK (max_capacity > 0),
    UNIQUE (line_id, day_type_id, departure_time, direction)
);

CREATE TABLE trip_instances (
    id TEXT NOT NULL PRIMARY KEY,
    trip_template_id TEXT NOT NULL REFERENCES trip_templates(id),
    date TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'NORMAL'
        CHECK (status IN ('NORMAL', 'DELAYED', 'CANCELLED', 'DIVERTED')),
    delay_minutes INTEGER NOT NULL DEFAULT 0 CHECK (delay_minutes >= 0),
    diverted_to_line_id TEXT REFERENCES lines(id),
    UNIQUE (trip_template_id, date)
);
CREATE INDEX trip_instances_by_date ON trip_instances (date);
