package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

const delayType = "DELAY"

// DelayInput is a staff delay update (spec 027, DE-01). DelayMinutes is the total delay from the
// planned times (AM-10); zero ends the delay.
type DelayInput struct {
	FirstStopScheduleID string `json:"first_stop_schedule_id"`
	DelayMinutes        *int   `json:"delay_minutes"`
	Description         string `json:"description"`
}

// DelayChange is the answer of a delay update. Disruption is the active DELAY record (nil when the
// delay was set to zero); Closed is the previous record that this update resolved, if any.
type DelayChange struct {
	Disruption   *Disruption `json:"disruption"`
	Closed       *Disruption `json:"closed,omitempty"`
	TripStatus   string      `json:"trip_status"`
	DelayMinutes int         `json:"delay_minutes"`
	Replayed     bool        `json:"-"`
}

// RecordTripDelay records a staff delay as a DELAY disruption and recalculates the remaining
// arrivals in the same transaction (FR6, DE-02…DE-05). Repeating the active delay changes nothing.
func (s *Store) RecordTripDelay(ctx context.Context, tripID string, input DelayInput, now time.Time) (DelayChange, error) {
	input.Description = strings.TrimSpace(input.Description)
	if input.DelayMinutes == nil || strings.TrimSpace(input.FirstStopScheduleID) == "" {
		return DelayChange{}, ErrDisruptionInput
	}
	minutes := *input.DelayMinutes
	shift, err := minuteDelay(minutes)
	if err != nil {
		return DelayChange{}, err
	}
	if minutes > 0 && input.Description == "" {
		return DelayChange{}, ErrDisruptionInput
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return DelayChange{}, err
	}
	defer tx.Rollback()

	trip, err := readStopSchedules(ctx, tx, tripID)
	if err != nil {
		return DelayChange{}, err
	}
	// DE-05: cancellations and diversions end through the resume flow of spec 012.
	if trip.Disruption != nil || (trip.Status != "NORMAL" && trip.Status != "DELAYED") {
		return DelayChange{}, ErrDisruptionConflict
	}
	active, err := activeDelay(ctx, tx, tripID)
	if err != nil {
		return DelayChange{}, err
	}
	// DE-04 (NFR3): the same update again returns the recorded state without a new effect.
	if active != nil && active.FirstStopScheduleID == input.FirstStopScheduleID && trip.DelayMinutes == minutes {
		return DelayChange{Disruption: active, TripStatus: trip.Status, DelayMinutes: minutes, Replayed: true}, nil
	}
	if active == nil && minutes == 0 && trip.DelayMinutes == 0 {
		if err := writeArrivalDelay(ctx, tx, trip.Stops, input.FirstStopScheduleID, 0); err != nil {
			return DelayChange{}, err
		}
		return DelayChange{TripStatus: trip.Status, Replayed: true}, nil
	}

	if err := writeArrivalDelay(ctx, tx, trip.Stops, input.FirstStopScheduleID, shift); err != nil {
		return DelayChange{}, err
	}
	change := DelayChange{TripStatus: delayStatus(minutes), DelayMinutes: minutes}
	if _, err := tx.ExecContext(ctx, "UPDATE trip_instances SET status = ?, delay_minutes = ? WHERE id = ?",
		change.TripStatus, minutes, tripID); err != nil {
		return DelayChange{}, err
	}
	stamp := now.UTC().Format(time.RFC3339Nano)
	if change.Closed, err = closeActiveDelay(ctx, tx, tripID, stamp); err != nil {
		return DelayChange{}, err
	}
	if minutes > 0 {
		id, err := uuid.NewRandom()
		if err != nil {
			return DelayChange{}, err
		}
		d := Disruption{
			DisruptionEffect: DisruptionEffect{ID: id.String(), Type: delayType, Status: occurrenceOpen},
			TripInstanceID:   tripID, FirstStopScheduleID: input.FirstStopScheduleID,
			Description: input.Description, StartTime: stamp,
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO disruptions (id, type, scope, trip_instance_id, start_time, status,
            description, first_stop_schedule_id) VALUES (?, 'DELAY', 'TRIP', ?, ?, 'ACTIVE', ?, ?)`,
			d.ID, tripID, d.StartTime, d.Description, d.FirstStopScheduleID); err != nil {
			return DelayChange{}, err
		}
		change.Disruption = &d
	}
	if err := tx.Commit(); err != nil {
		return DelayChange{}, err
	}
	return change, nil
}

func activeDelay(ctx context.Context, tx *sql.Tx, tripID string) (*Disruption, error) {
	row := tx.QueryRowContext(ctx, `SELECT `+disruptionColumns+` FROM disruptions d
        WHERE d.trip_instance_id = ? AND d.scope = 'TRIP' AND d.type = 'DELAY' AND d.status = 'ACTIVE'
        ORDER BY julianday(d.start_time) DESC, d.id DESC LIMIT 1`, tripID)
	d, err := scanDisruption(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

// closeActiveDelay resolves the active DELAY record of the trip at the given time and returns it, or
// nil when there is none. The row stays in the history (MI-07).
func closeActiveDelay(ctx context.Context, tx *sql.Tx, tripID, stamp string) (*Disruption, error) {
	active, err := activeDelay(ctx, tx, tripID)
	if err != nil || active == nil {
		return nil, err
	}
	active.Status, active.EndTime = resolved, stamp
	if _, err := tx.ExecContext(ctx, "UPDATE disruptions SET status = ?, end_time = ? WHERE id = ?",
		active.Status, active.EndTime, active.ID); err != nil {
		return nil, err
	}
	return active, nil
}

// TripEventFacts holds the trip fields the Core disruption events carry
// (contracts/events/trip-disruption-base.json and the per-event extensions).
type TripEventFacts struct {
	TripInstanceID string
	TripTemplateID string
	LineID         string
	LineCode       string
	ServiceDate    string
	DepartureTime  string
	StopIDs        []string
	stopOf         map[string]string
}

// StopIDsOf maps stop occurrence IDs to their distinct stop IDs (for skipped_stop_ids).
func (f TripEventFacts) StopIDsOf(occurrences []string) []string {
	ids := make([]string, 0, len(occurrences))
	seen := make(map[string]bool)
	for _, occurrence := range occurrences {
		if id, ok := f.stopOf[occurrence]; ok && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids
}

// instanceSchedule returns the join that reads the line and departure of a trip instance (DE-11).
// The instance_templates view (staff network management, PR #99) holds the schedule version each
// instance was created from, so editing a schedule does not change the events of older trips (MI-07).
// Without that view a schedule has a single version: the template itself.
func (s *Store) instanceSchedule(ctx context.Context) (string, error) {
	var versioned bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS (
        SELECT 1 FROM sqlite_master WHERE type = 'view' AND name = 'instance_templates')`).Scan(&versioned); err != nil {
		return "", err
	}
	if versioned {
		return "instance_templates t ON t.instance_id = i.id", nil
	}
	return "trip_templates t ON t.id = i.trip_template_id", nil
}

// EventFacts reads the trip data published with each disruption event (spec 027, DE-06).
func (s *Store) EventFacts(ctx context.Context, tripID string) (TripEventFacts, error) {
	facts := TripEventFacts{TripInstanceID: tripID, StopIDs: make([]string, 0), stopOf: make(map[string]string)}
	schedule, err := s.instanceSchedule(ctx)
	if err != nil {
		return TripEventFacts{}, err
	}
	err = s.db.QueryRowContext(ctx, `SELECT i.trip_template_id, t.line_id, l.code, i.date, t.departure_time
        FROM trip_instances i JOIN `+schedule+` JOIN lines l ON l.id = t.line_id WHERE i.id = ?`, tripID).
		Scan(&facts.TripTemplateID, &facts.LineID, &facts.LineCode, &facts.ServiceDate, &facts.DepartureTime)
	if errors.Is(err, sql.ErrNoRows) {
		return TripEventFacts{}, ErrNotFound
	}
	if err != nil {
		return TripEventFacts{}, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, stop_id FROM stop_schedules
        WHERE trip_instance_id = ? ORDER BY sequence_order`, tripID)
	if err != nil {
		return TripEventFacts{}, err
	}
	defer rows.Close()
	seen := make(map[string]bool)
	for rows.Next() {
		var occurrence, stop string
		if err := rows.Scan(&occurrence, &stop); err != nil {
			return TripEventFacts{}, err
		}
		facts.stopOf[occurrence] = stop
		if !seen[stop] {
			seen[stop] = true
			facts.StopIDs = append(facts.StopIDs, stop)
		}
	}
	return facts, rows.Err()
}
