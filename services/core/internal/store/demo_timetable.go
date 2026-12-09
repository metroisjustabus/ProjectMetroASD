package store

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"time"
)

// OpenDemoTimetable uses its own temporary database, even when DB_PATH is set (FR4).
func OpenDemoTimetable(ctx context.Context, now time.Time) (*Store, func(), error) {
	directory, err := os.MkdirTemp("", "metro-network-demo-")
	if err != nil {
		return nil, nil, err
	}
	network, err := open(ctx, filepath.Join(directory, "core.db"), true)
	if err != nil {
		_ = os.RemoveAll(directory)
		return nil, nil, err
	}
	cleanup := func() {
		_ = network.Close()
		_ = os.RemoveAll(directory)
	}
	if err := network.SeedNetwork(ctx, now); err != nil {
		cleanup()
		return nil, nil, err
	}
	if err := network.seedDemoPassages(ctx); err != nil {
		cleanup()
		return nil, nil, err
	}
	return network, cleanup, nil
}

type demoPassage struct {
	tripID, date, departure, stopID string
	position                        int
}

func (s *Store) seedDemoPassages(ctx context.Context) error {
	location, err := time.LoadLocation(serviceZone)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Small demo from the L1 outbound examples in design/index.html. The regular seed keeps only the timetable inputs.
	passages, err := queryList(ctx, tx, `SELECT i.id, i.date, t.departure_time, ls.stop_id, ls.sequence_order
		FROM trip_instances i JOIN instance_templates t ON t.instance_id = i.id
		JOIN lines l ON l.id = t.line_id JOIN line_stops ls ON ls.line_id = l.id
		WHERE l.code = 'L1' AND t.direction = 'OUTBOUND' AND ls.sequence_order <= 5 AND ls.valid_from<=i.date AND (ls.valid_until IS NULL OR ls.valid_until>i.date)`,
		func(row *sql.Rows) (demoPassage, error) {
			var passage demoPassage
			err := row.Scan(&passage.tripID, &passage.date, &passage.departure, &passage.stopID, &passage.position)
			return passage, err
		})
	if err != nil {
		return err
	}
	for _, passage := range passages {
		start, err := time.ParseInLocation(time.DateTime, passage.date+" "+passage.departure, location)
		if err != nil {
			return err
		}
		planned := start.Add(time.Duration(2*(passage.position-1)) * time.Minute).UTC().Format(time.RFC3339)
		if _, err := tx.ExecContext(ctx, `INSERT INTO stop_schedules
			(id, trip_instance_id, stop_id, sequence_order, scheduled_arrival, scheduled_departure, estimated_arrival)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, seedID("demo-stop-timetable", passage.tripID, passage.stopID),
			passage.tripID, passage.stopID, passage.position, planned, planned, planned); err != nil {
			return err
		}
	}
	return tx.Commit()
}
