-- FR2-FR4, MI-07: retain historical routes and template snapshots.
ALTER TABLE stops ADD COLUMN is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0,1));
ALTER TABLE day_type_exceptions ADD COLUMN is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0,1));
CREATE TABLE line_stops_new (
    id TEXT NOT NULL PRIMARY KEY,
    line_id TEXT NOT NULL REFERENCES lines(id),
    stop_id TEXT NOT NULL REFERENCES stops(id),
    sequence_order INTEGER NOT NULL CHECK(sequence_order >= 1),
    distance_km REAL CHECK(distance_km >= 0),
    route_version TEXT NOT NULL,
    valid_from TEXT NOT NULL,
    valid_until TEXT CHECK(valid_until >= valid_from),
    minutes_from_previous INTEGER NOT NULL CHECK(minutes_from_previous >= 0),
    UNIQUE(line_id, route_version, sequence_order)
);
INSERT INTO line_stops_new
SELECT ls.id, ls.line_id, ls.stop_id, ls.sequence_order, ls.distance_km,
       ls.line_id, '0001-01-01', NULL,
       CASE WHEN ls.sequence_order = 1 THEN 0
            WHEN s.code BETWEEN 'STOP_19' AND 'STOP_33' THEN 3 ELSE 2 END
FROM line_stops ls JOIN stops s ON s.id = ls.stop_id;
DROP TABLE line_stops;
ALTER TABLE line_stops_new RENAME TO line_stops;
CREATE INDEX line_stops_by_stop ON line_stops(stop_id);
CREATE INDEX route_validity ON line_stops(line_id, valid_from, valid_until);

CREATE TABLE trip_templates_new (
    id TEXT NOT NULL PRIMARY KEY,
    line_id TEXT NOT NULL REFERENCES lines(id),
    day_type_id TEXT NOT NULL REFERENCES day_types(id),
    departure_time TEXT NOT NULL,
    direction TEXT NOT NULL CHECK(direction IN ('OUTBOUND','INBOUND')),
    max_capacity INTEGER NOT NULL CHECK(max_capacity > 0),
    is_active INTEGER NOT NULL DEFAULT 1 CHECK(is_active IN (0,1))
);
INSERT INTO trip_templates_new SELECT id,line_id,day_type_id,departure_time,direction,max_capacity,1 FROM trip_templates;
DROP TABLE trip_templates;
ALTER TABLE trip_templates_new RENAME TO trip_templates;

CREATE TABLE trip_template_versions (
    id TEXT NOT NULL PRIMARY KEY,
    trip_template_id TEXT NOT NULL REFERENCES trip_templates(id),
    line_id TEXT NOT NULL REFERENCES lines(id),
    day_type_id TEXT NOT NULL REFERENCES day_types(id),
    departure_time TEXT NOT NULL,
    direction TEXT NOT NULL CHECK(direction IN ('OUTBOUND','INBOUND')),
    max_capacity INTEGER NOT NULL CHECK(max_capacity > 0),
    valid_from TEXT NOT NULL,
    valid_until TEXT CHECK(valid_until >= valid_from)
);
INSERT INTO trip_template_versions SELECT id,id,line_id,day_type_id,departure_time,direction,max_capacity,'0001-01-01',NULL FROM trip_templates;
CREATE INDEX template_version_date ON trip_template_versions(trip_template_id,valid_from,valid_until);
CREATE INDEX template_version_slot ON trip_template_versions(line_id,day_type_id,departure_time,direction,valid_from,valid_until);
ALTER TABLE trip_instances ADD COLUMN trip_template_version_id TEXT REFERENCES trip_template_versions(id);
UPDATE trip_instances SET trip_template_version_id = trip_template_id;
-- Compatibility for legacy fixtures; every production generation supplies an explicit version.
CREATE VIEW instance_templates AS
SELECT i.id AS instance_id, COALESCE(v.line_id,t.line_id) AS line_id,
       COALESCE(v.day_type_id,t.day_type_id) AS day_type_id,
       COALESCE(v.departure_time,t.departure_time) AS departure_time,
       COALESCE(v.direction,t.direction) AS direction,
       COALESCE(v.max_capacity,t.max_capacity) AS max_capacity
FROM trip_instances i JOIN trip_templates t ON t.id=i.trip_template_id
LEFT JOIN trip_template_versions v ON v.id=i.trip_template_version_id;
