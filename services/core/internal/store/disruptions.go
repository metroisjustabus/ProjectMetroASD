package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	cancellation   = "CANCELLATION"
	diversion      = "DIVERSION"
	occurrenceOpen = "ACTIVE"
	resolved       = "RESOLVED"
	awaitingResume = "AWAITING_RESUME"
	keepOutcome    = "KEEP_OUTCOME"
)

var (
	ErrDisruptionInput    = errors.New("invalid disruption details")
	ErrDisruptionConflict = errors.New("the trip or occurrence does not allow this action")
)

type DisruptionInput struct {
	Type                   string   `json:"type"`
	FirstStopScheduleID    string   `json:"first_stop_schedule_id"`
	Description            string   `json:"description"`
	DestinationLineID      string   `json:"destination_line_id"`
	OmittedStopScheduleIDs []string `json:"omitted_stop_schedule_ids"`
}

type DisruptionEffect struct {
	description         string
	destinationLineCode string
	ID                  string `json:"id"`
	Type                string `json:"type"`
	Status              string `json:"status"`
	DestinationLineID   string `json:"destination_line_id,omitempty"`
}

type Disruption struct {
	DisruptionEffect
	TripInstanceID         string   `json:"trip_instance_id"`
	FirstStopScheduleID    string   `json:"first_stop_schedule_id"`
	Description            string   `json:"description"`
	OmittedStopScheduleIDs []string `json:"omitted_stop_schedule_ids,omitempty"`
	StartTime              string   `json:"start_time"`
	EndTime                string   `json:"end_time,omitempty"`
	ResolutionOutcome      string   `json:"resolution_outcome,omitempty"`
	ResumedAt              string   `json:"resumed_at,omitempty"`
}

// DisruptionChange is the answer of a disruption write. ClosedDelay is the DELAY record that a resume
// without delay resolved, if any.
type DisruptionChange struct {
	Disruption   Disruption  `json:"disruption"`
	ClosedDelay  *Disruption `json:"closed_delay,omitempty"`
	TripStatus   string      `json:"trip_status"`
	DelayMinutes int         `json:"delay_minutes"`
}

type DisruptionHistory struct {
	TripInstanceID      string       `json:"trip_instance_id"`
	CurrentDisruptionID string       `json:"current_disruption_id,omitempty"`
	Disruptions         []Disruption `json:"disruptions"`
}

const disruptionColumns = `COALESCE(d.id, ''), COALESCE(d.trip_instance_id, ''), COALESCE(d.type, ''),
    COALESCE(d.status, ''), COALESCE(d.first_stop_schedule_id, ''), COALESCE(d.description, ''),
    COALESCE(d.destination_line_id, ''), COALESCE(d.omitted_stop_schedule_ids, '[]'),
    COALESCE(d.start_time, ''), COALESCE(d.end_time, ''), COALESCE(d.resolution_outcome, ''), COALESCE(d.resumed_at, '')`

func scanDisruption(row interface{ Scan(...any) error }, prefix ...any) (Disruption, error) {
	var d Disruption
	var omitted string
	if err := row.Scan(append(prefix, &d.ID, &d.TripInstanceID, &d.Type, &d.Status, &d.FirstStopScheduleID,
		&d.Description, &d.DestinationLineID, &omitted, &d.StartTime, &d.EndTime, &d.ResolutionOutcome, &d.ResumedAt)...); err != nil {
		return Disruption{}, err
	}
	if err := json.Unmarshal([]byte(omitted), &d.OmittedStopScheduleIDs); err != nil {
		return Disruption{}, fmt.Errorf("decode omitted stop occurrences: %w", err)
	}
	return d, nil
}

func (s *Store) Disruptions(ctx context.Context, tripID string) (DisruptionHistory, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT t.id, COALESCE(t.current_disruption_id, ''), `+disruptionColumns+`
        FROM trip_instances t
        LEFT JOIN disruptions d ON d.trip_instance_id = t.id AND d.scope = 'TRIP'
        WHERE t.id = ? ORDER BY julianday(d.start_time), d.id`, tripID)
	if err != nil {
		return DisruptionHistory{}, err
	}
	defer rows.Close()
	history := DisruptionHistory{Disruptions: make([]Disruption, 0)}
	for rows.Next() {
		d, err := scanDisruption(rows, &history.TripInstanceID, &history.CurrentDisruptionID)
		if err != nil {
			return DisruptionHistory{}, err
		}
		if d.ID != "" {
			history.Disruptions = append(history.Disruptions, d)
		}
	}
	if err := rows.Err(); err != nil {
		return DisruptionHistory{}, err
	}
	if history.TripInstanceID == "" {
		return DisruptionHistory{}, ErrNotFound
	}
	return history, nil
}

// projectDisruption leaves the FR4/FR6 timetable intact while the occurrence affects service.
func projectDisruption(stops []StopSchedule, kind string, firstSequence int, omittedJSON string) error {
	if kind == cancellation {
		for i := range stops {
			if stops[i].SequenceOrder >= firstSequence {
				stops[i].ServiceEffect = "CANCELLED"
			}
		}
		return nil
	}
	var omitted []string
	if err := json.Unmarshal([]byte(omittedJSON), &omitted); err != nil {
		return fmt.Errorf("decode stop schedule effect: %w", err)
	}
	for i := range stops {
		if slices.Contains(omitted, stops[i].ID) {
			stops[i].ServiceEffect = "NOT_SERVED"
		}
	}
	return nil
}

func (s *Store) changeDisruption(ctx context.Context, change func(*sql.Tx) (DisruptionChange, error)) (DisruptionChange, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return DisruptionChange{}, err
	}
	defer tx.Rollback()
	update, err := change(tx)
	if err != nil {
		return DisruptionChange{}, err
	}
	if err := tx.Commit(); err != nil {
		return DisruptionChange{}, err
	}
	return update, nil
}

func (s *Store) CreateDisruption(ctx context.Context, tripID string, input DisruptionInput, now time.Time) (DisruptionChange, error) {
	input.Description = strings.TrimSpace(input.Description)
	if input.Description == "" || (input.Type != cancellation && input.Type != diversion) {
		return DisruptionChange{}, ErrDisruptionInput
	}
	return s.changeDisruption(ctx, func(tx *sql.Tx) (DisruptionChange, error) {
		trip, err := readStopSchedules(ctx, tx, tripID)
		if err != nil {
			return DisruptionChange{}, err
		}
		if trip.Disruption != nil || (trip.Status != "NORMAL" && trip.Status != "DELAYED") {
			return DisruptionChange{}, ErrDisruptionConflict
		}
		if err := validateDisruption(ctx, tx, trip, input); err != nil {
			return DisruptionChange{}, err
		}

		id, err := uuid.NewRandom()
		if err != nil {
			return DisruptionChange{}, err
		}
		d := Disruption{
			DisruptionEffect: DisruptionEffect{ID: id.String(), Type: input.Type, Status: occurrenceOpen, DestinationLineID: input.DestinationLineID},
			TripInstanceID:   tripID, FirstStopScheduleID: input.FirstStopScheduleID, Description: input.Description,
			StartTime: now.UTC().Format(time.RFC3339Nano), OmittedStopScheduleIDs: input.OmittedStopScheduleIDs,
		}
		omitted, err := json.Marshal(append([]string{}, d.OmittedStopScheduleIDs...))
		if err != nil {
			return DisruptionChange{}, err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO disruptions (id, type, scope, trip_instance_id, start_time, status,
            description, first_stop_schedule_id, destination_line_id, omitted_stop_schedule_ids)
            VALUES (?, ?, 'TRIP', ?, ?, ?, ?, ?, NULLIF(?, ''), ?)`, d.ID, d.Type, tripID, d.StartTime, d.Status,
			d.Description, d.FirstStopScheduleID, d.DestinationLineID, string(omitted))
		if err != nil {
			return DisruptionChange{}, err
		}
		status := "CANCELLED"
		if d.Type == diversion {
			status = "DIVERTED"
		}
		if _, err := tx.ExecContext(ctx, `UPDATE trip_instances
            SET status = ?, diverted_to_line_id = NULLIF(?, ''), current_disruption_id = ? WHERE id = ?`,
			status, d.DestinationLineID, d.ID, tripID); err != nil {
			return DisruptionChange{}, err
		}
		return DisruptionChange{Disruption: d, TripStatus: status, DelayMinutes: trip.DelayMinutes}, nil
	})
}

func validateDisruption(ctx context.Context, tx *sql.Tx, trip TripStopSchedules, input DisruptionInput) error {
	first := slices.IndexFunc(trip.Stops, func(stop StopSchedule) bool {
		return stop.ID == input.FirstStopScheduleID && stop.Status == "SERVED"
	})
	if first < 0 {
		return fmt.Errorf("%w: choose a served stop occurrence on the trip", ErrDisruptionInput)
	}
	if input.Type == cancellation {
		if input.DestinationLineID != "" || len(input.OmittedStopScheduleIDs) > 0 {
			return fmt.Errorf("%w: diversion details require a diversion", ErrDisruptionInput)
		}
		return nil
	}

	var destinationValid bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (
        SELECT 1 FROM lines destination, trip_instances i
        JOIN trip_templates t ON t.id = i.trip_template_id
        WHERE i.id = ? AND destination.id = ? AND destination.id <> t.line_id
    )`, trip.TripInstanceID, input.DestinationLineID).Scan(&destinationValid); err != nil {
		return err
	}
	if !destinationValid || input.OmittedStopScheduleIDs == nil {
		return fmt.Errorf("%w: choose a different destination line and specify the omitted occurrences", ErrDisruptionInput)
	}

	eligible := make(map[string]bool)
	for _, stop := range trip.Stops[first:] {
		if stop.Status == "SERVED" {
			eligible[stop.ID] = true
		}
	}
	for _, id := range input.OmittedStopScheduleIDs {
		if !eligible[id] {
			return fmt.Errorf("%w: omitted stop occurrences must be distinct and belong to the affected segment", ErrDisruptionInput)
		}
		delete(eligible, id)
	}
	return nil
}

func currentDisruption(ctx context.Context, tx *sql.Tx, id string) (DisruptionChange, error) {
	var change DisruptionChange
	var currentID string
	row := tx.QueryRowContext(ctx, `SELECT t.status, t.delay_minutes, COALESCE(t.current_disruption_id, ''), `+disruptionColumns+`
        FROM disruptions d JOIN trip_instances t ON t.id = d.trip_instance_id
        WHERE d.id = ? AND d.scope = 'TRIP' AND d.type IN ('CANCELLATION', 'DIVERSION')`, id)
	d, err := scanDisruption(row, &change.TripStatus, &change.DelayMinutes, &currentID)
	if errors.Is(err, sql.ErrNoRows) {
		return DisruptionChange{}, ErrNotFound
	}
	if err != nil {
		return DisruptionChange{}, err
	}
	if currentID != d.ID {
		return DisruptionChange{}, ErrDisruptionConflict
	}
	change.Disruption = d
	return change, nil
}

// ResolveDisruption closes the record while preserving the operating outcome (MI-04).
func (s *Store) ResolveDisruption(ctx context.Context, id, outcome string, now time.Time) (DisruptionChange, error) {
	if outcome != awaitingResume && outcome != keepOutcome {
		return DisruptionChange{}, ErrDisruptionInput
	}
	return s.changeDisruption(ctx, func(tx *sql.Tx) (DisruptionChange, error) {
		change, err := currentDisruption(ctx, tx, id)
		if err != nil {
			return DisruptionChange{}, err
		}
		d := &change.Disruption
		if d.Status != occurrenceOpen {
			return DisruptionChange{}, ErrDisruptionConflict
		}
		d.Status, d.ResolutionOutcome, d.EndTime = resolved, outcome, now.UTC().Format(time.RFC3339Nano)
		if _, err := tx.ExecContext(ctx, "UPDATE disruptions SET status = ?, resolution_outcome = ?, end_time = ? WHERE id = ?",
			d.Status, d.ResolutionOutcome, d.EndTime, id); err != nil {
			return DisruptionChange{}, err
		}
		return change, nil
	})
}

// ResumeDisruption pairs the schedule recalculation and the transition out of a disruption.
func (s *Store) ResumeDisruption(ctx context.Context, id, firstStopScheduleID string, delayMinutes int, now time.Time) (DisruptionChange, error) {
	delay, err := minuteDelay(delayMinutes)
	if err != nil {
		return DisruptionChange{}, err
	}
	return s.changeDisruption(ctx, func(tx *sql.Tx) (DisruptionChange, error) {
		change, err := currentDisruption(ctx, tx, id)
		if err != nil {
			return DisruptionChange{}, err
		}
		d := &change.Disruption
		if d.Status != resolved || d.ResolutionOutcome != awaitingResume {
			return DisruptionChange{}, ErrDisruptionConflict
		}
		trip, err := readStopSchedules(ctx, tx, d.TripInstanceID)
		if err != nil {
			return DisruptionChange{}, err
		}
		first := slices.IndexFunc(trip.Stops, func(stop StopSchedule) bool { return stop.ID == firstStopScheduleID })
		affected := slices.IndexFunc(trip.Stops, func(stop StopSchedule) bool { return stop.ID == d.FirstStopScheduleID })
		if affected < 0 || first < affected {
			return DisruptionChange{}, ErrInvalidDelayStop
		}
		if err := writeArrivalDelay(ctx, tx, trip.Stops, firstStopScheduleID, delay); err != nil {
			return DisruptionChange{}, err
		}
		change.TripStatus, change.DelayMinutes = delayStatus(delayMinutes), delayMinutes
		if _, err := tx.ExecContext(ctx, `UPDATE trip_instances SET status = ?, delay_minutes = ?,
            diverted_to_line_id = NULL, current_disruption_id = NULL WHERE id = ?`,
			change.TripStatus, change.DelayMinutes, d.TripInstanceID); err != nil {
			return DisruptionChange{}, err
		}
		d.ResumedAt = now.UTC().Format(time.RFC3339Nano)
		if delayMinutes == 0 {
			// DE-10: the trip runs on time again, so a delay recorded before the cancellation or
			// diversion must not stay ACTIVE in the history.
			if change.ClosedDelay, err = closeActiveDelay(ctx, tx, d.TripInstanceID, d.ResumedAt); err != nil {
				return DisruptionChange{}, err
			}
		}
		if _, err := tx.ExecContext(ctx, "UPDATE disruptions SET resumed_at = ? WHERE id = ?", d.ResumedAt, id); err != nil {
			return DisruptionChange{}, err
		}
		return change, nil
	})
}
