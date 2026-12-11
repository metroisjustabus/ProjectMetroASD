package store

import (
	"context"
	"database/sql"
	"time"
)

type PlannedPassage struct {
	ID                 string `json:"id"`
	TripInstanceID     string `json:"trip_instance_id"`
	LineID             string `json:"line_id"`
	LineCode           string `json:"line_code"`
	LineName           string `json:"line_name"`
	LineColor          string `json:"line_color"`
	Direction          string `json:"direction"`
	ScheduledArrival   string `json:"scheduled_arrival"`
	ScheduledDeparture string `json:"scheduled_departure"`
}

type StopTimetable struct {
	StopID         string           `json:"stop_id"`
	ServiceDate    string           `json:"service_date"`
	AvailableDates []string         `json:"available_dates"`
	IsDemo         bool             `json:"is_demo"`
	Schedules      []PlannedPassage `json:"schedules"`
}

// Timetable reads scheduled occurrences by service date, including those after midnight (FR4, AM-02).
// With a destination, FR5 matches a later served occurrence on the same dated trip.
func (s *Store) Timetable(ctx context.Context, stopID, serviceDate, destinationID string, now time.Time) (StopTimetable, error) {
	var stopsFound int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM stops WHERE id = ? OR id = ?", stopID, destinationID).
		Scan(&stopsFound); err != nil {
		return StopTimetable{}, err
	}
	if stopsFound == 0 || (destinationID != "" && stopsFound != 2) {
		return StopTimetable{}, ErrNotFound
	}
	location, err := time.LoadLocation(serviceZone)
	if err != nil {
		return StopTimetable{}, err
	}
	today := now.In(location)
	dates, err := queryList(ctx, s.db, `SELECT DISTINCT date FROM trip_instances
		WHERE date BETWEEN ? AND ? ORDER BY date`, func(row *sql.Rows) (string, error) {
		var date string
		err := row.Scan(&date)
		return date, err
	}, today.Format(dateLayout), today.AddDate(0, 0, 7).Format(dateLayout))
	if err != nil {
		return StopTimetable{}, err
	}
	passages, err := queryList(ctx, s.db, `SELECT s.id, i.id, l.id, l.code, l.name, l.color, t.direction, s.scheduled_arrival, s.scheduled_departure
		FROM stop_schedules s
		JOIN trip_instances i ON i.id = s.trip_instance_id
		JOIN instance_templates t ON t.instance_id = i.id
		JOIN lines l ON l.id = t.line_id
		WHERE s.stop_id = ? AND i.date = ?
			AND (? = '' OR (s.status = 'SERVED' AND EXISTS (
				SELECT 1 FROM stop_schedules destination
				WHERE destination.trip_instance_id = s.trip_instance_id
					AND destination.stop_id = ?
					AND destination.sequence_order > s.sequence_order
					AND destination.status = 'SERVED'
			)))
		ORDER BY s.scheduled_departure, s.id`, func(row *sql.Rows) (PlannedPassage, error) {
		var passage PlannedPassage
		err := row.Scan(&passage.ID, &passage.TripInstanceID, &passage.LineID, &passage.LineCode, &passage.LineName, &passage.LineColor, &passage.Direction,
			&passage.ScheduledArrival, &passage.ScheduledDeparture)
		return passage, err
	}, stopID, serviceDate, destinationID, destinationID)
	if err != nil {
		return StopTimetable{}, err
	}
	return StopTimetable{StopID: stopID, ServiceDate: serviceDate, AvailableDates: dates, IsDemo: s.timetableDemo, Schedules: passages}, nil
}
