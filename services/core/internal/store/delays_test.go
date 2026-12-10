package store

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func minutes(n int) *int { return &n }

// Spec 019, DE-02…DE-05, DE-08.
func TestRecordTripDelayKeepsHistoryAndRecalculates(t *testing.T) {
	s, _, tripID, otherID := scheduleFixture(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 4, 8, 5, 0, 0, time.UTC)
	other := readSchedules(t, s, otherID)

	first, err := s.RecordTripDelay(ctx, tripID, DelayInput{FirstStopScheduleID: "repeat", DelayMinutes: minutes(6), Description: "Traffic"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if first.Replayed || first.TripStatus != "DELAYED" || first.DelayMinutes != 6 || first.Closed != nil ||
		first.Disruption == nil || first.Disruption.Type != "DELAY" || first.Disruption.Status != "ACTIVE" {
		t.Fatalf("first delay: %+v", first)
	}
	got := readSchedules(t, s, tripID)
	wantEstimates := []string{"2026-12-04T08:00:00Z", "2026-12-04T08:10:00Z", "2026-12-04T08:26:00Z", "2026-12-04T08:36:00Z"}
	for i, stop := range got.Stops {
		if stop.EstimatedArrival != wantEstimates[i] {
			t.Fatalf("stop %d estimate %s, want %s", i, stop.EstimatedArrival, wantEstimates[i])
		}
	}
	if got.Disruption != nil {
		t.Fatalf("a delay must not set the cancellation/diversion effect: %+v", got.Disruption)
	}
	if !reflect.DeepEqual(readSchedules(t, s, otherID), other) {
		t.Fatal("another trip changed")
	}

	replay, err := s.RecordTripDelay(ctx, tripID, DelayInput{FirstStopScheduleID: "repeat", DelayMinutes: minutes(6), Description: "Traffic"}, now.Add(time.Minute))
	if err != nil || !replay.Replayed || replay.Disruption == nil || replay.Disruption.ID != first.Disruption.ID {
		t.Fatalf("replay: %+v, %v", replay, err)
	}

	second, err := s.RecordTripDelay(ctx, tripID, DelayInput{FirstStopScheduleID: "repeat", DelayMinutes: minutes(3), Description: "Traffic easing"}, now.Add(2*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if second.Closed == nil || second.Closed.ID != first.Disruption.ID || second.Closed.Status != "RESOLVED" ||
		second.Disruption == nil || second.Disruption.ID == first.Disruption.ID {
		t.Fatalf("new value must close the previous record: %+v", second)
	}
	if got := readSchedules(t, s, tripID); got.Stops[2].EstimatedArrival != "2026-12-04T08:23:00Z" {
		t.Fatalf("3 minutes: %+v", got.Stops[2])
	}

	ended, err := s.RecordTripDelay(ctx, tripID, DelayInput{FirstStopScheduleID: "repeat", DelayMinutes: minutes(0)}, now.Add(3*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if ended.TripStatus != "NORMAL" || ended.Disruption != nil || ended.Closed == nil || ended.Closed.ID != second.Disruption.ID {
		t.Fatalf("zero ends the delay: %+v", ended)
	}
	if got := readSchedules(t, s, tripID); got.Status != "NORMAL" || got.Stops[3].EstimatedArrival != "2026-12-04T08:30:00Z" {
		t.Fatalf("zero restores planned times: %+v", got)
	}
	again, err := s.RecordTripDelay(ctx, tripID, DelayInput{FirstStopScheduleID: "repeat", DelayMinutes: minutes(0)}, now.Add(4*time.Minute))
	if err != nil || !again.Replayed {
		t.Fatalf("zero twice: %+v, %v", again, err)
	}

	history, err := s.Disruptions(ctx, tripID)
	if err != nil || len(history.Disruptions) != 2 {
		t.Fatalf("history: %+v, %v", history, err)
	}
	for _, d := range history.Disruptions {
		if d.Type != "DELAY" || d.Status != "RESOLVED" || d.EndTime == "" {
			t.Fatalf("history keeps resolved delays: %+v", d)
		}
	}
}

func TestRecordTripDelayRejectsWithoutChanges(t *testing.T) {
	s, _, tripID, _ := scheduleFixture(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 4, 8, 5, 0, 0, time.UTC)
	before := readSchedules(t, s, tripID)
	cases := []struct {
		name  string
		input DelayInput
		want  error
	}{
		{"missing minutes", DelayInput{FirstStopScheduleID: "second", Description: "x"}, ErrDisruptionInput},
		{"negative", DelayInput{FirstStopScheduleID: "second", DelayMinutes: minutes(-1), Description: "x"}, ErrInvalidDelay},
		{"no description", DelayInput{FirstStopScheduleID: "second", DelayMinutes: minutes(4)}, ErrDisruptionInput},
		{"other trip occurrence", DelayInput{FirstStopScheduleID: "other", DelayMinutes: minutes(4), Description: "x"}, ErrInvalidDelayStop},
	}
	for _, tc := range cases {
		if _, err := s.RecordTripDelay(ctx, tripID, tc.input, now); !errors.Is(err, tc.want) {
			t.Fatalf("%s: got %v, want %v", tc.name, err, tc.want)
		}
	}
	if _, err := s.RecordTripDelay(ctx, "missing", DelayInput{FirstStopScheduleID: "second", DelayMinutes: minutes(4), Description: "x"}, now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown trip: %v", err)
	}
	if !reflect.DeepEqual(readSchedules(t, s, tripID), before) {
		t.Fatal("rejected delays changed the trip")
	}

	if _, err := s.CreateDisruption(ctx, tripID, DisruptionInput{Type: cancellation, FirstStopScheduleID: "second", Description: "Closed"}, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RecordTripDelay(ctx, tripID, DelayInput{FirstStopScheduleID: "second", DelayMinutes: minutes(4), Description: "x"}, now); !errors.Is(err, ErrDisruptionConflict) {
		t.Fatalf("delay on a cancelled trip: %v", err)
	}
}

func TestEventFactsListsDistinctStops(t *testing.T) {
	s, _, tripID, _ := scheduleFixture(t)
	facts, err := s.EventFacts(context.Background(), tripID)
	if err != nil {
		t.Fatal(err)
	}
	if facts.TripTemplateID == "" || facts.LineID == "" || facts.ServiceDate != "2026-12-04" || facts.DepartureTime == "" {
		t.Fatalf("facts: %+v", facts)
	}
	// "first" and "repeat" serve the same stop: it appears once (uniqueItems in the contract).
	if len(facts.StopIDs) != 3 {
		t.Fatalf("stop ids: %v", facts.StopIDs)
	}
	if got := facts.StopIDsOf([]string{"repeat", "first", "unknown"}); len(got) != 1 || got[0] != facts.StopIDs[0] {
		t.Fatalf("skipped stops: %v", got)
	}
	if _, err := s.EventFacts(context.Background(), "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown trip: %v", err)
	}
}

// DE-10: delay, cancellation, resolution and resume. Only a resume without delay ends the delay.
func TestResumeWithoutDelayClosesThePreviousDelay(t *testing.T) {
	for _, tc := range []struct {
		name       string
		delay      int
		wantStatus string
		wantDelay  string
	}{
		{"on time", 0, "NORMAL", "RESOLVED"},
		{"still late", 4, "DELAYED", "ACTIVE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _, tripID, _ := scheduleFixture(t)
			ctx := context.Background()
			now := time.Date(2026, 12, 4, 8, 5, 0, 0, time.UTC)
			delay, err := s.RecordTripDelay(ctx, tripID, DelayInput{FirstStopScheduleID: "second", DelayMinutes: minutes(6), Description: "Traffic"}, now)
			if err != nil {
				t.Fatal(err)
			}
			cancelled, err := s.CreateDisruption(ctx, tripID, DisruptionInput{Type: cancellation, FirstStopScheduleID: "second", Description: "Closed"}, now.Add(time.Minute))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.ResolveDisruption(ctx, cancelled.Disruption.ID, awaitingResume, now.Add(2*time.Minute)); err != nil {
				t.Fatal(err)
			}
			resumedAt := now.Add(3 * time.Minute)
			change, err := s.ResumeDisruption(ctx, cancelled.Disruption.ID, "second", tc.delay, resumedAt)
			if err != nil || change.TripStatus != tc.wantStatus {
				t.Fatalf("resume: %+v, %v", change, err)
			}
			closed := tc.wantDelay == "RESOLVED"
			if closed != (change.ClosedDelay != nil) || (closed && change.ClosedDelay.ID != delay.Disruption.ID) {
				t.Fatalf("closed delay: %+v", change.ClosedDelay)
			}
			history, err := s.Disruptions(ctx, tripID)
			if err != nil || len(history.Disruptions) != 2 {
				t.Fatalf("history: %+v, %v", history, err)
			}
			for _, d := range history.Disruptions {
				if d.ID != delay.Disruption.ID {
					continue
				}
				if d.Status != tc.wantDelay || (closed && d.EndTime != resumedAt.Format(time.RFC3339Nano)) || (!closed && d.EndTime != "") {
					t.Fatalf("delay record: %+v", d)
				}
			}
		})
	}
}

// DE-11: with versioned schedules (instance_templates, PR #99) the events carry the line and the
// departure the trip was created with, not the latest values of the template.
func TestEventFactsUseTheScheduleVersionOfTheInstance(t *testing.T) {
	s, _, tripID, _ := scheduleFixture(t)
	ctx := context.Background()
	before, err := s.EventFacts(ctx, tripID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`DROP VIEW IF EXISTS instance_templates;
        CREATE TABLE published_schedule AS SELECT i.id AS instance_id, t.line_id, t.departure_time
            FROM trip_instances i JOIN trip_templates t ON t.id = i.trip_template_id;
        CREATE VIEW instance_templates AS SELECT * FROM published_schedule;
        UPDATE trip_templates SET departure_time = '23:59:00',
            line_id = (SELECT id FROM lines WHERE id <> trip_templates.line_id LIMIT 1)
            WHERE id = (SELECT trip_template_id FROM trip_instances WHERE id = '` + tripID + `')`); err != nil {
		t.Fatal(err)
	}
	after, err := s.EventFacts(ctx, tripID)
	if err != nil || !reflect.DeepEqual(after, before) {
		t.Fatalf("facts changed with the template:\n%+v\n%+v (%v)", before, after, err)
	}
}
