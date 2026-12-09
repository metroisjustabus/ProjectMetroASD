package store

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func scheduleFixture(t *testing.T) (*Store, string, string, string) {
	t.Helper()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "core.db")
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	if err := s.SeedNetwork(ctx, now); err != nil {
		t.Fatal(err)
	}
	lines, err := s.Lines(ctx)
	if err != nil || len(lines) == 0 {
		t.Fatalf("seeded lines: %v", err)
	}
	trips, err := s.Trips(ctx, "2026-12-04", lines[0].ID)
	if err != nil || len(trips) < 2 {
		t.Fatalf("seeded trips: %v", err)
	}
	stops, err := s.LineStops(ctx, lines[0].ID)
	if err != nil || len(stops) < 3 {
		t.Fatalf("seeded stops: %v", err)
	}
	tripID, otherID := trips[0].ID, trips[1].ID
	// A repeated stop has a different occurrence ID. Insertion order differs from travel order.
	insertSchedule(t, s.db, "last", tripID, stops[2].ID, 4, "2026-12-04T08:30:00Z")
	insertSchedule(t, s.db, "first", tripID, stops[0].ID, 1, "2026-12-04T08:00:00Z")
	insertSchedule(t, s.db, "repeat", tripID, stops[0].ID, 3, "2026-12-04T08:20:00Z")
	insertSchedule(t, s.db, "second", tripID, stops[1].ID, 2, "2026-12-04T08:10:00Z")
	insertSchedule(t, s.db, "other", otherID, stops[0].ID, 1, "2026-12-04T09:00:00Z")
	return s, path, tripID, otherID
}

func insertSchedule(t *testing.T, db *sql.DB, id, tripID, stopID string, sequence int, arrival string) {
	t.Helper()
	_, err := db.Exec(`INSERT INTO stop_schedules
        (id, trip_instance_id, stop_id, sequence_order, scheduled_arrival, scheduled_departure, estimated_arrival)
        VALUES (?, ?, ?, ?, ?, ?, ?)`, id, tripID, stopID, sequence, arrival, arrival, arrival)
	if err != nil {
		t.Fatal(err)
	}
}

func readSchedules(t *testing.T, s *Store, tripID string) TripStopSchedules {
	t.Helper()
	got, err := s.StopSchedules(context.Background(), tripID)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestApplyTripDelayRecalculatesRemainingOccurrences(t *testing.T) {
	s, path, tripID, otherID := scheduleFixture(t)
	ctx := context.Background()
	before := readSchedules(t, s, tripID)
	other := readSchedules(t, s, otherID)
	if before.Stops[0].StopID != before.Stops[2].StopID ||
		before.Stops[0].ID == before.Stops[2].ID ||
		before.Stops[2].ID != "repeat" {
		t.Fatalf("unexpected ordered schedule: %+v", before.Stops)
	}
	for _, step := range []struct {
		delay  int
		status string
		third  string
		last   string
	}{
		{6, "DELAYED", "2026-12-04T08:26:00Z", "2026-12-04T08:36:00Z"},
		{6, "DELAYED", "2026-12-04T08:26:00Z", "2026-12-04T08:36:00Z"},
		{3, "DELAYED", "2026-12-04T08:23:00Z", "2026-12-04T08:33:00Z"},
		{0, "NORMAL", "2026-12-04T08:20:00Z", "2026-12-04T08:30:00Z"},
	} {
		if err := s.ApplyTripDelay(ctx, tripID, "repeat", step.delay); err != nil {
			t.Fatal(err)
		}
		want := before
		want.Status, want.DelayMinutes = step.status, step.delay
		want.Stops = append([]StopSchedule(nil), before.Stops...)
		want.Stops[2].EstimatedArrival, want.Stops[3].EstimatedArrival = step.third, step.last
		if got := readSchedules(t, s, tripID); !reflect.DeepEqual(got, want) {
			t.Fatalf("delay %d: got %+v, want %+v", step.delay, got, want)
		}
	}
	if got := readSchedules(t, s, otherID); !reflect.DeepEqual(got, other) {
		t.Fatalf("unrelated trip changed: %+v", got)
	}
	if err := s.ApplyTripDelay(ctx, tripID, "repeat", 6); err != nil {
		t.Fatal(err)
	}
	want := readSchedules(t, s, tripID)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if got := readSchedules(t, reopened, tripID); !reflect.DeepEqual(got, want) {
		t.Fatalf("reopened schedule: got %+v, want %+v", got, want)
	}
}

func TestApplyTripDelayPreservesStateOnRejection(t *testing.T) {
	s, _, tripID, _ := scheduleFixture(t)
	ctx := context.Background()
	if err := s.ApplyTripDelay(ctx, tripID, "first", 20); err != nil {
		t.Fatal(err)
	}
	before := readSchedules(t, s, tripID)
	for _, rejected := range []struct {
		trip, occurrence string
		delay            int
		want             error
	}{
		{"missing", "repeat", 5, ErrNotFound},
		{tripID, "other", 5, ErrInvalidDelayStop},
		{tripID, "repeat", -1, ErrInvalidDelay},
		{tripID, "repeat", math.MaxInt, ErrInvalidDelay},
		{tripID, "repeat", 0, ErrDelayOrder},
	} {
		err := s.ApplyTripDelay(ctx, rejected.trip, rejected.occurrence, rejected.delay)
		if !errors.Is(err, rejected.want) {
			t.Fatalf("got %v, want %v", err, rejected.want)
		}
		if got := readSchedules(t, s, tripID); !reflect.DeepEqual(got, before) {
			t.Fatalf("rejected update changed schedule: %+v", got)
		}
	}

	// Force the final trip write to fail after the stop updates have run.
	if _, err := s.db.Exec(`CREATE TRIGGER reject_delay BEFORE UPDATE OF delay_minutes ON trip_instances
        BEGIN SELECT RAISE(ABORT, 'fixture write failure'); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.ApplyTripDelay(ctx, tripID, "first", 9); err == nil {
		t.Fatal("expected the trip write to fail")
	}
	if got := readSchedules(t, s, tripID); !reflect.DeepEqual(got, before) {
		t.Fatalf("the transaction committed a partial schedule: %+v", got)
	}
}

func TestApplyTripDelayOverMidnightPreservesUnservedStops(t *testing.T) {
	s, _, tripID, _ := scheduleFixture(t)
	ctx := context.Background()
	if _, err := s.db.Exec(`UPDATE stop_schedules SET status = 'SKIPPED' WHERE id = 'repeat';
        UPDATE stop_schedules SET scheduled_arrival = '2026-12-04T23:58:00Z',
        scheduled_departure = '2026-12-04T23:58:00Z', estimated_arrival = '2026-12-04T23:58:00Z'
        WHERE id = 'last'`); err != nil {
		t.Fatal(err)
	}
	before := readSchedules(t, s, tripID)
	if err := s.ApplyTripDelay(ctx, tripID, "repeat", 6); !errors.Is(err, ErrInvalidDelayStop) {
		t.Fatalf("expected skipped occurrence to be rejected, got %v", err)
	}
	if err := s.ApplyTripDelay(ctx, tripID, "second", 6); err != nil {
		t.Fatal(err)
	}
	after := readSchedules(t, s, tripID)
	if after.Stops[2] != before.Stops[2] || after.Stops[3].EstimatedArrival != "2026-12-05T00:04:00Z" {
		t.Fatalf("unexpected imported schedule: %+v", after)
	}
	var date string
	if err := s.db.QueryRow("SELECT date FROM trip_instances WHERE id = ?", tripID).Scan(&date); err != nil || date != "2026-12-04" {
		t.Fatalf("service date: %q, %v", date, err)
	}
	if _, err := s.db.Exec("UPDATE trip_instances SET status = 'CANCELLED' WHERE id = ?", tripID); err != nil {
		t.Fatal(err)
	}
	if err := s.ApplyTripDelay(ctx, tripID, "second", 4); !errors.Is(err, ErrDelayConflict) {
		t.Fatalf("expected cancelled trip to reject the update, got %v", err)
	}
}
