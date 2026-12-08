package store

import (
	"context"
	"database/sql"
	"errors"
)

type Line struct {
	ID       string `json:"id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Color    string `json:"color"`
	IsActive bool   `json:"is_active"`
}

type Stop struct {
	ID        string   `json:"id"`
	Code      string   `json:"code"`
	Name      string   `json:"name"`
	Zone      string   `json:"zone"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

type LineStop struct {
	Stop
	SequenceOrder int `json:"sequence_order"`
}

type StopDetails struct {
	Stop
	Lines []Line `json:"lines"`
}

type TripInstance struct {
	ID             string `json:"id"`
	LineID         string `json:"line_id"`
	TripTemplateID string `json:"trip_template_id"`
	DepartureTime  string `json:"departure_time"`
	Date           string `json:"date"`
	Direction      string `json:"direction"`
	Status         string `json:"status"`
}

type queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func queryList[T any](ctx context.Context, db queryer, query string, scan func(*sql.Rows) (T, error), args ...any) ([]T, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]T, 0)
	for rows.Next() {
		value, err := scan(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, rows.Err()
}

func scanLine(row *sql.Rows) (Line, error) {
	var line Line
	err := row.Scan(&line.ID, &line.Code, &line.Name, &line.Color, &line.IsActive)
	return line, err
}

const lineColumns = "l.id, l.code, l.name, l.color, l.is_active"
const stopColumns = "s.id, s.code, s.name, s.zone, s.latitude, s.longitude"

func (s *Store) Lines(ctx context.Context) ([]Line, error) {
	return queryList(ctx, s.db, "SELECT "+lineColumns+" FROM lines l ORDER BY l.code", scanLine)
}

func (s *Store) Stops(ctx context.Context) ([]Stop, error) {
	return queryList(ctx, s.db, "SELECT "+stopColumns+" FROM stops s ORDER BY s.code", func(row *sql.Rows) (Stop, error) {
		var stop Stop
		err := row.Scan(&stop.ID, &stop.Code, &stop.Name, &stop.Zone, &stop.Latitude, &stop.Longitude)
		return stop, err
	})
}

func (s *Store) LineStops(ctx context.Context, lineID string) ([]LineStop, error) {
	var found bool
	err := s.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM lines WHERE id = ?)", lineID).Scan(&found)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrNotFound
	}
	return queryList(ctx, s.db, "SELECT "+stopColumns+`, ls.sequence_order
        FROM line_stops ls JOIN stops s ON s.id = ls.stop_id
        WHERE ls.line_id = ? ORDER BY ls.sequence_order`, func(row *sql.Rows) (LineStop, error) {
		var stop LineStop
		err := row.Scan(&stop.ID, &stop.Code, &stop.Name, &stop.Zone, &stop.Latitude, &stop.Longitude, &stop.SequenceOrder)
		return stop, err
	}, lineID)
}

func (s *Store) Stop(ctx context.Context, stopID string) (StopDetails, error) {
	var stop StopDetails
	err := s.db.QueryRowContext(ctx, "SELECT "+stopColumns+" FROM stops s WHERE s.id = ?", stopID).
		Scan(&stop.ID, &stop.Code, &stop.Name, &stop.Zone, &stop.Latitude, &stop.Longitude)
	if errors.Is(err, sql.ErrNoRows) {
		return StopDetails{}, ErrNotFound
	}
	if err != nil {
		return StopDetails{}, err
	}
	stop.Lines, err = queryList(ctx, s.db, "SELECT DISTINCT "+lineColumns+`
        FROM lines l JOIN line_stops ls ON ls.line_id = l.id
        WHERE ls.stop_id = ? ORDER BY l.code`, scanLine, stopID)
	return stop, err
}

// TripID checks that an ID refers to a dated instance (AM-02).
func (s *Store) TripID(ctx context.Context, id string) (string, error) {
	var tripID string
	err := s.db.QueryRowContext(ctx, "SELECT id FROM trip_instances WHERE id = ?", id).Scan(&tripID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return tripID, err
}

func (s *Store) Trips(ctx context.Context, date, lineID string) ([]TripInstance, error) {
	query := `SELECT i.id, t.line_id, i.trip_template_id, t.departure_time, i.date, t.direction, i.status
        FROM trip_instances i JOIN trip_templates t ON t.id = i.trip_template_id
        WHERE i.date = ?`
	args := []any{date}
	if lineID != "" {
		query += " AND t.line_id = ?"
		args = append(args, lineID)
	}
	query += " ORDER BY t.departure_time, i.id"
	return queryList(ctx, s.db, query, func(row *sql.Rows) (TripInstance, error) {
		var trip TripInstance
		err := row.Scan(&trip.ID, &trip.LineID, &trip.TripTemplateID, &trip.DepartureTime,
			&trip.Date, &trip.Direction, &trip.Status)
		return trip, err
	}, args...)
}
