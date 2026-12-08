package store

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestDiversionProjectsOmittedOccurrencesAndResumesWithoutDelay(t *testing.T) {
	s, _, tripID, otherID := scheduleFixture(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 4, 8, 0, 0, 0, time.UTC)
	lines, err := s.Lines(ctx)
	if err != nil || len(lines) < 2 {
		t.Fatalf("seeded lines: %v", err)
	}
	if err := s.ApplyTripDelay(ctx, tripID, "second", 6); err != nil {
		t.Fatal(err)
	}
	other := readSchedules(t, s, otherID)
	input := DisruptionInput{
		Type: diversion, FirstStopScheduleID: "second", Description: "Alternate route",
		DestinationLineID: lines[1].ID, OmittedStopScheduleIDs: []string{"repeat"},
	}
	for _, invalidOmissions := range [][]string{{"first"}, {"repeat", "repeat"}, {"other"}} {
		bad := input
		bad.OmittedStopScheduleIDs = invalidOmissions
		if _, err := s.CreateDisruption(ctx, tripID, bad, now); !errors.Is(err, ErrDisruptionInput) {
			t.Fatalf("omitted %v: got %v, want invalid input", invalidOmissions, err)
		}
	}
	bad := input
	bad.DestinationLineID = "missing"
	if _, err := s.CreateDisruption(ctx, tripID, bad, now); !errors.Is(err, ErrDisruptionInput) {
		t.Fatalf("unknown destination line: %v", err)
	}
	bad = input
	bad.FirstStopScheduleID = "other"
	if _, err := s.CreateDisruption(ctx, tripID, bad, now); !errors.Is(err, ErrDisruptionInput) {
		t.Fatalf("first stop from another trip: %v", err)
	}
	history, err := s.Disruptions(ctx, tripID)
	if err != nil || len(history.Disruptions) != 0 {
		t.Fatalf("rejected changes wrote history: %+v, %v", history, err)
	}

	change, err := s.CreateDisruption(ctx, tripID, input, now)
	if err != nil {
		t.Fatal(err)
	}
	dr := readSchedules(t, s, tripID)
	if dr.Status != "DIVERTED" || dr.Disruption == nil || dr.Disruption.DestinationLineID != lines[1].ID ||
		dr.Stops[0].ServiceEffect != "" || dr.Stops[1].ServiceEffect != "" || dr.Stops[2].ServiceEffect != "NOT_SERVED" ||
		dr.Stops[3].ServiceEffect != "" || dr.Stops[2].Status != "SERVED" {
		t.Fatalf("diversion projection: %+v", dr)
	}
	if got := readSchedules(t, s, otherID); !reflect.DeepEqual(got, other) {
		t.Fatalf("diversion affected another trip: %+v", got)
	}
	id := change.Disruption.ID
	if _, err := s.ResolveDisruption(ctx, id, awaitingResume, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	// Force the history write to fail after the schedule and trip have already been updated.
	if _, err := s.db.Exec(`CREATE TRIGGER reject_resume BEFORE UPDATE OF resumed_at ON disruptions
        BEGIN SELECT RAISE(ABORT, 'fixture write failure'); END`); err != nil {
		t.Fatal(err)
	}
	before := readSchedules(t, s, tripID)
	if _, err := s.ResumeDisruption(ctx, id, "second", 0, now.Add(2*time.Minute)); err == nil {
		t.Fatal("expected the history write to fail")
	}
	if got := readSchedules(t, s, tripID); !reflect.DeepEqual(got, before) {
		t.Fatalf("failed resume committed partial state: %+v", got)
	}
	if _, err := s.db.Exec("DROP TRIGGER reject_resume"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ResumeDisruption(ctx, id, "second", 0, now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	regular := readSchedules(t, s, tripID)
	if regular.Status != "NORMAL" || regular.DelayMinutes != 0 || regular.Disruption != nil ||
		regular.Stops[2].EstimatedArrival != "2026-12-04T08:20:00Z" {
		t.Fatalf("resume without delay: %+v", regular)
	}
	history, err = s.Disruptions(ctx, tripID)
	if err != nil || len(history.Disruptions) != 1 || history.Disruptions[0].ResumedAt == "" ||
		!reflect.DeepEqual(history.Disruptions[0].OmittedStopScheduleIDs, []string{"repeat"}) {
		t.Fatalf("diversion history: %+v, %v", history, err)
	}
}

func TestConcurrentDisruptionsAndDefinitiveCancellation(t *testing.T) {
	s, _, tripID, _ := scheduleFixture(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 4, 8, 0, 0, 0, time.UTC)
	input := DisruptionInput{Type: cancellation, FirstStopScheduleID: "repeat", Description: "Road closed"}
	var waiting sync.WaitGroup
	errs := make(chan error, 2)
	for range 2 {
		waiting.Add(1)
		go func() {
			defer waiting.Done()
			_, err := s.CreateDisruption(ctx, tripID, input, now)
			errs <- err
		}()
	}
	waiting.Wait()
	close(errs)
	succeeded, conflicted := 0, 0
	for err := range errs {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, ErrDisruptionConflict):
			conflicted++
		default:
			t.Fatal(err)
		}
	}
	if succeeded != 1 || conflicted != 1 {
		t.Fatalf("concurrent results: %d succeeded, %d conflicted", succeeded, conflicted)
	}
	history, err := s.Disruptions(ctx, tripID)
	if err != nil || len(history.Disruptions) != 1 || history.CurrentDisruptionID != history.Disruptions[0].ID {
		t.Fatalf("expected one persisted outcome: %+v, %v", history, err)
	}
	id := history.CurrentDisruptionID
	if _, err := s.ResolveDisruption(ctx, id, keepOutcome, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ResumeDisruption(ctx, id, "repeat", 0, now.Add(2*time.Minute)); !errors.Is(err, ErrDisruptionConflict) {
		t.Fatalf("definitive cancellation allowed resume: %v", err)
	}
	stillCancelled := readSchedules(t, s, tripID)
	if stillCancelled.Status != "CANCELLED" || stillCancelled.Disruption == nil || stillCancelled.Disruption.Status != "RESOLVED" ||
		stillCancelled.Stops[1].ServiceEffect != "" || stillCancelled.Stops[2].ServiceEffect != "CANCELLED" {
		t.Fatalf("resolve changed the definitive cancellation: %+v", stillCancelled)
	}
}

func TestCreateDisruptionRollsBackWhenTripWriteFails(t *testing.T) {
	s, _, tripID, _ := scheduleFixture(t)
	ctx := context.Background()
	before := readSchedules(t, s, tripID)
	if _, err := s.db.Exec(`CREATE TRIGGER reject_disruption BEFORE UPDATE OF current_disruption_id ON trip_instances
        BEGIN SELECT RAISE(ABORT, 'fixture write failure'); END`); err != nil {
		t.Fatal(err)
	}
	input := DisruptionInput{Type: cancellation, FirstStopScheduleID: "repeat", Description: "Road closed"}
	if _, err := s.CreateDisruption(ctx, tripID, input, time.Now()); err == nil {
		t.Fatal("expected the trip write to fail")
	}
	if got := readSchedules(t, s, tripID); !reflect.DeepEqual(got, before) {
		t.Fatalf("failed creation changed the trip: %+v", got)
	}
	history, err := s.Disruptions(ctx, tripID)
	if err != nil || len(history.Disruptions) != 0 || history.CurrentDisruptionID != "" {
		t.Fatalf("failed creation wrote history: %+v, %v", history, err)
	}
}
