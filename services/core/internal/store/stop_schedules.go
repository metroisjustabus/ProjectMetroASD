package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"
)

var (
	ErrInvalidDelay     = errors.New("invalid delay in minutes")
	ErrInvalidDelayStop = errors.New("first remaining stop must be served by the trip")
	ErrDelayConflict    = errors.New("the trip status does not allow delay updates")
	ErrDelayOrder       = errors.New("the estimated arrivals would be out of order")
)

type StopSchedule struct {
	ID                 string `json:"id"`
	StopID             string `json:"stop_id"`
	SequenceOrder      int    `json:"sequence_order"`
	ScheduledArrival   string `json:"scheduled_arrival"`
	ScheduledDeparture string `json:"scheduled_departure"`
	EstimatedArrival   string `json:"estimated_arrival"`
	Status             string `json:"status"`
}

type TripStopSchedules struct {
	TripInstanceID string         `json:"trip_instance_id"`
	Status         string         `json:"status"`
	DelayMinutes   int            `json:"delay_minutes"`
	Stops          []StopSchedule `json:"stops"`
}

// StopSchedules reads the trip and its stop occurrences from the same SQLite snapshot (FR6).
func (s *Store) StopSchedules(ctx context.Context, tripID string) (TripStopSchedules, error) {
	return readStopSchedules(ctx, s.db, tripID)
}

func readStopSchedules(ctx context.Context, db queryer, tripID string) (TripStopSchedules, error) {
	rows, err := db.QueryContext(ctx, `SELECT t.id, t.status, t.delay_minutes, s.id,
        COALESCE(s.stop_id, ''), COALESCE(s.sequence_order, 0), COALESCE(s.scheduled_arrival, ''),
        COALESCE(s.scheduled_departure, ''), COALESCE(s.estimated_arrival, ''), COALESCE(s.status, '')
        FROM trip_instances t LEFT JOIN stop_schedules s ON s.trip_instance_id = t.id
        WHERE t.id = ? ORDER BY s.sequence_order`, tripID)
	if err != nil {
		return TripStopSchedules{}, err
	}
	defer rows.Close()

	schedules := TripStopSchedules{Stops: make([]StopSchedule, 0)}
	found := false
	for rows.Next() {
		var id sql.NullString
		var stop StopSchedule
		if err := rows.Scan(&schedules.TripInstanceID, &schedules.Status, &schedules.DelayMinutes, &id,
			&stop.StopID, &stop.SequenceOrder, &stop.ScheduledArrival, &stop.ScheduledDeparture,
			&stop.EstimatedArrival, &stop.Status); err != nil {
			return TripStopSchedules{}, err
		}
		found = true
		if id.Valid {
			stop.ID = id.String
			schedules.Stops = append(schedules.Stops, stop)
		}
	}
	if err := rows.Err(); err != nil {
		return TripStopSchedules{}, err
	}
	if !found {
		return TripStopSchedules{}, ErrNotFound
	}
	return schedules, nil
}

// ApplyTripDelay uses the total delay from planned arrivals, so retrying the same update is safe (FR6, AM-10).
func (s *Store) ApplyTripDelay(ctx context.Context, tripID, firstStopScheduleID string, delayMinutes int) error {
	if delayMinutes < 0 || int64(delayMinutes) > math.MaxInt64/int64(time.Minute) {
		return ErrInvalidDelay
	}
	delay := time.Duration(delayMinutes) * time.Minute
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	schedules, err := readStopSchedules(ctx, tx, tripID)
	if err != nil {
		return err
	}
	if schedules.Status != "NORMAL" && schedules.Status != "DELAYED" {
		return ErrDelayConflict
	}
	first := slices.IndexFunc(schedules.Stops, func(stop StopSchedule) bool {
		return stop.ID == firstStopScheduleID && stop.Status == "SERVED"
	})
	if first < 0 {
		return ErrInvalidDelayStop
	}
	if err := recalculateArrivals(schedules.Stops, first, delay); err != nil {
		return err
	}
	for _, stop := range schedules.Stops[first:] {
		if stop.Status != "SERVED" {
			continue
		}
		if _, err := tx.ExecContext(ctx, "UPDATE stop_schedules SET estimated_arrival = ? WHERE id = ?",
			stop.EstimatedArrival, stop.ID); err != nil {
			return err
		}
	}
	status := "NORMAL"
	if delayMinutes > 0 {
		status = "DELAYED"
	}
	if _, err := tx.ExecContext(ctx, "UPDATE trip_instances SET status = ?, delay_minutes = ? WHERE id = ?",
		status, delayMinutes, tripID); err != nil {
		return err
	}
	return tx.Commit()
}

func recalculateArrivals(stops []StopSchedule, first int, delay time.Duration) error {
	var previous time.Time
	for index := range stops {
		stop := &stops[index]
		if stop.Status != "SERVED" {
			continue
		}
		rawTime := stop.EstimatedArrival
		if index >= first {
			rawTime = stop.ScheduledArrival
		}
		arrival, err := time.Parse(time.RFC3339, rawTime)
		if err != nil {
			return fmt.Errorf("read arrival time for stop schedule %s: %w", stop.ID, err)
		}
		if index >= first {
			arrival = arrival.Add(delay).UTC()
			if arrival.Year() > 9999 {
				return ErrInvalidDelay
			}
			stop.EstimatedArrival = arrival.Format(time.RFC3339Nano)
		}
		if !previous.IsZero() && arrival.Before(previous) {
			return ErrDelayOrder
		}
		previous = arrival
	}
	return nil
}
