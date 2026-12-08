package store

import (
	"context"
	"database/sql"
	"time"
)

type PlannedPassage struct {
	ID                 string `json:"id"`
	LineID             string `json:"line_id"`
	LineCode           string `json:"line_code"`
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
func (s *Store) Timetable(ctx context.Context, stopID, serviceDate string, now time.Time) (StopTimetable, error) {
	var exists bool
	if err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM stops WHERE id = ?)", stopID).
		Scan(&exists); err != nil {
		return StopTimetable{}, err
	}
	if !exists {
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
	passages, err := queryList(ctx, s.db, `SELECT s.id, l.id, l.code, t.direction, s.scheduled_arrival, s.scheduled_departure
		FROM stop_schedules s
		JOIN trip_instances i ON i.id = s.trip_instance_id
		JOIN trip_templates t ON t.id = i.trip_template_id
		JOIN lines l ON l.id = t.line_id
		WHERE s.stop_id = ? AND i.date = ?
		ORDER BY s.scheduled_departure, s.id`, func(row *sql.Rows) (PlannedPassage, error) {
		var passage PlannedPassage
		err := row.Scan(&passage.ID, &passage.LineID, &passage.LineCode, &passage.Direction,
			&passage.ScheduledArrival, &passage.ScheduledDeparture)
		return passage, err
	}, stopID, serviceDate)
	if err != nil {
		return StopTimetable{}, err
	}
	return StopTimetable{StopID: stopID, ServiceDate: serviceDate, AvailableDates: dates, IsDemo: s.timetableDemo, Schedules: passages}, nil
}
