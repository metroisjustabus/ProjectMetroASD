package store

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func minutes(n int) *int { return &n }

// Spec 027, DE-02…DE-05, DE-08.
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
