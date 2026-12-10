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
	stopName           string
	ID                 string `json:"id"`
	StopID             string `json:"stop_id"`
	SequenceOrder      int    `json:"sequence_order"`
	ScheduledArrival   string `json:"scheduled_arrival"`
	ScheduledDeparture string `json:"scheduled_departure"`
	EstimatedArrival   string `json:"estimated_arrival"`
	Status             string `json:"status"`
	ServiceEffect      string `json:"service_effect,omitempty"`
}

type TripStopSchedules struct {
	lineCode       string
	MaxCapacity    int               `json:"max_capacity"`
	TripInstanceID string            `json:"trip_instance_id"`
	Status         string            `json:"status"`
	DelayMinutes   int               `json:"delay_minutes"`
	Stops          []StopSchedule    `json:"stops"`
	Disruption     *DisruptionEffect `json:"disruption,omitempty"`
}

// StopSchedules reads the trip and its stop occurrences from the same SQLite snapshot (FR6).
func (s *Store) StopSchedules(ctx context.Context, tripID string) (TripStopSchedules, error) {
	return readStopSchedules(ctx, s.db, tripID)
}

func readStopSchedules(ctx context.Context, db queryer, tripID string) (TripStopSchedules, error) {
	rows, err := db.QueryContext(ctx, `SELECT t.id, t.status, t.delay_minutes, s.id,
        COALESCE(s.stop_id, ''), COALESCE(s.sequence_order, 0), COALESCE(s.scheduled_arrival, ''),
        COALESCE(s.scheduled_departure, ''), COALESCE(s.estimated_arrival, ''), COALESCE(s.status, ''),
        l.code, template.max_capacity, COALESCE(p.name, ''), COALESCE(d.description, ''), COALESCE(destination.code, ''),
        d.id, COALESCE(d.type, ''), COALESCE(d.status, ''), COALESCE(d.destination_line_id, ''),
        COALESCE(first.sequence_order, 0), COALESCE(d.omitted_stop_schedule_ids, '[]')
        FROM trip_instances t
        JOIN instance_templates template ON template.instance_id = t.id
        JOIN lines l ON l.id = template.line_id
        LEFT JOIN stop_schedules s ON s.trip_instance_id = t.id
        LEFT JOIN stops p ON p.id = s.stop_id
        LEFT JOIN disruptions d ON d.id = t.current_disruption_id
        LEFT JOIN lines destination ON destination.id = d.destination_line_id
        LEFT JOIN stop_schedules first ON first.id = d.first_stop_schedule_id
        WHERE t.id = ? ORDER BY s.sequence_order`, tripID)
	if err != nil {
		return TripStopSchedules{}, err
	}
	defer rows.Close()

	schedules := TripStopSchedules{Stops: make([]StopSchedule, 0)}
	found := false
	var effectID sql.NullString
	var effect DisruptionEffect
	var firstSequence int
	var omitted string
	for rows.Next() {
		var id sql.NullString
		var stop StopSchedule
		if err := rows.Scan(&schedules.TripInstanceID, &schedules.Status, &schedules.DelayMinutes, &id,
			&stop.StopID, &stop.SequenceOrder, &stop.ScheduledArrival, &stop.ScheduledDeparture,
			&stop.EstimatedArrival, &stop.Status, &schedules.lineCode, &schedules.MaxCapacity, &stop.stopName,
			&effect.description, &effect.destinationLineCode, &effectID, &effect.Type, &effect.Status,
			&effect.DestinationLineID, &firstSequence, &omitted); err != nil {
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
	if effectID.Valid {
		effect.ID = effectID.String
		schedules.Disruption = &effect
		if err := projectDisruption(schedules.Stops, effect.Type, firstSequence, omitted); err != nil {
			return TripStopSchedules{}, err
		}
	}
	return schedules, nil
}

// ApplyTripDelay uses the total delay from planned arrivals, so retrying the same update is safe (FR6, AM-10).
func (s *Store) ApplyTripDelay(ctx context.Context, tripID, firstStopScheduleID string, delayMinutes int) error {
	delay, err := minuteDelay(delayMinutes)
	if err != nil {
		return err
	}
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
	if err := writeArrivalDelay(ctx, tx, schedules.Stops, firstStopScheduleID, delay); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE trip_instances SET status = ?, delay_minutes = ? WHERE id = ?",
		delayStatus(delayMinutes), delayMinutes, tripID); err != nil {
		return err
	}
	return tx.Commit()
}

func minuteDelay(minutes int) (time.Duration, error) {
	if minutes < 0 || int64(minutes) > math.MaxInt64/int64(time.Minute) {
		return 0, ErrInvalidDelay
	}
	return time.Duration(minutes) * time.Minute, nil
}

func delayStatus(minutes int) string {
	if minutes > 0 {
		return "DELAYED"
	}
	return "NORMAL"
}

// writeArrivalDelay shares the FR6 calculation across delay updates and transactional restarts.
func writeArrivalDelay(ctx context.Context, tx *sql.Tx, stops []StopSchedule, firstStopScheduleID string, delay time.Duration) error {
	first := slices.IndexFunc(stops, func(stop StopSchedule) bool {
		return stop.ID == firstStopScheduleID && stop.Status == "SERVED"
	})
	if first < 0 {
		return ErrInvalidDelayStop
	}
	if err := recalculateArrivals(stops, first, delay); err != nil {
		return err
	}
	for _, stop := range stops[first:] {
		if stop.Status != "SERVED" {
			continue
		}
		if _, err := tx.ExecContext(ctx, "UPDATE stop_schedules SET estimated_arrival = ? WHERE id = ?",
			stop.EstimatedArrival, stop.ID); err != nil {
			return err
		}
	}
	return nil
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
