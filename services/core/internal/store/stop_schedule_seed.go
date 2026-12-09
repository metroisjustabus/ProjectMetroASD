package store

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Spec 018 (DS-01…DS-04): every seeded trip gets its stop occurrences from docs/seed/01.

type lineStopMinute struct {
	stopID string
	minute int
}

// segmentMinutes is the time to reach a stop from the previous one (docs/seed/01): 2 min in
// Coimbra up to Quinta da Ponte, 3 min from Ceira (STOP_19) to Serpins (STOP_33).
func segmentMinutes(stopCode string) int {
	number, err := strconv.Atoi(strings.TrimPrefix(stopCode, "STOP_"))
	if err == nil && number >= 19 && number <= 33 {
		return 3
	}
	return 2
}

// outboundMinutes gives each line's stops in outbound order with the minutes from the terminal.
func outboundMinutes(ctx context.Context, tx *sql.Tx) (map[string][]lineStopMinute, error) {
	type row struct{ lineID, stopID, code string }
	rows, err := queryList(ctx, tx, `SELECT ls.line_id, s.id, s.code FROM line_stops ls
		JOIN stops s ON s.id = ls.stop_id ORDER BY ls.line_id, ls.sequence_order`,
		func(r *sql.Rows) (row, error) {
			var value row
			err := r.Scan(&value.lineID, &value.stopID, &value.code)
			return value, err
		})
	if err != nil {
		return nil, err
	}
	lines := make(map[string][]lineStopMinute)
	for _, value := range rows {
		stops := lines[value.lineID]
		minute := 0
		if len(stops) > 0 {
			minute = stops[len(stops)-1].minute + segmentMinutes(value.code)
		}
		lines[value.lineID] = append(stops, lineStopMinute{stopID: value.stopID, minute: minute})
	}
	return lines, nil
}

// travelOrder applies DS-02: inbound runs the stops backwards with min_volta = min_total − min_ida.
func travelOrder(stops []lineStopMinute, direction string) []lineStopMinute {
	if direction != "INBOUND" || len(stops) == 0 {
		return stops
	}
	total := stops[len(stops)-1].minute
	reversed := make([]lineStopMinute, 0, len(stops))
	for index := len(stops) - 1; index >= 0; index-- {
		reversed = append(reversed, lineStopMinute{stopID: stops[index].stopID, minute: total - stops[index].minute})
	}
	return reversed
}

type unscheduledTrip struct {
	id, date, departure, direction, lineID string
}

// SeedStopSchedules fills the trips that have no stop occurrences yet. Existing rows keep their
// estimated arrivals, statuses and disruptions (DS-04, MI-07).
func (s *Store) SeedStopSchedules(ctx context.Context) error {
	location, err := time.LoadLocation(serviceZone)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	lines, err := outboundMinutes(ctx, tx)
	if err != nil {
		return fmt.Errorf("read line stops: %w", err)
	}
	trips, err := queryList(ctx, tx, `SELECT i.id, i.date, t.departure_time, t.direction, t.line_id
		FROM trip_instances i JOIN trip_templates t ON t.id = i.trip_template_id
		WHERE NOT EXISTS (SELECT 1 FROM stop_schedules s WHERE s.trip_instance_id = i.id)`,
		func(r *sql.Rows) (unscheduledTrip, error) {
			var trip unscheduledTrip
			err := r.Scan(&trip.id, &trip.date, &trip.departure, &trip.direction, &trip.lineID)
			return trip, err
		})
	if err != nil {
		return fmt.Errorf("read trips without stop schedules: %w", err)
	}
	insert, err := tx.PrepareContext(ctx, `INSERT INTO stop_schedules
		(id, trip_instance_id, stop_id, sequence_order, scheduled_arrival, scheduled_departure, estimated_arrival)
		VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`)
	if err != nil {
		return err
	}
	defer insert.Close()

	for _, trip := range trips {
		// DS-03: the template time is local Europe/Lisbon on the trip date; stored in UTC.
		start, err := time.ParseInLocation(time.DateTime, trip.date+" "+trip.departure, location)
		if err != nil {
			return fmt.Errorf("read departure of trip %s: %w", trip.id, err)
		}
		for index, stop := range travelOrder(lines[trip.lineID], trip.direction) {
			planned := start.Add(time.Duration(stop.minute) * time.Minute).UTC().Format(time.RFC3339)
			if _, err := insert.ExecContext(ctx, seedID("stop-schedule", trip.id, stop.stopID),
				trip.id, stop.stopID, index+1, planned, planned, planned); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
