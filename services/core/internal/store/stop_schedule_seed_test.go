package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// Spec 018 (DS-01…DS-04).
func seededSchedules(t *testing.T) (*Store, context.Context) {
	t.Helper()
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "core.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	// Friday 2026-12-04: weekday templates; Lisbon is UTC in December.
	if err := s.SeedNetwork(ctx, time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedStopSchedules(ctx); err != nil {
		t.Fatal(err)
	}
	return s, ctx
}

func tripID(t *testing.T, s *Store, line, direction, departure string) string {
	t.Helper()
	var id string
	if err := s.db.QueryRow(`SELECT i.id FROM trip_instances i
		JOIN trip_templates t ON t.id = i.trip_template_id JOIN lines l ON l.id = t.line_id
		WHERE l.code = ? AND t.direction = ? AND t.departure_time = ? AND i.date = '2026-12-04'`,
		line, direction, departure).Scan(&id); err != nil {
		t.Fatalf("%s %s %s: %v", line, direction, departure, err)
	}
	return id
}

func TestSeedStopSchedulesFollowsSeedMinutes(t *testing.T) {
	s, ctx := seededSchedules(t)
	cases := []struct {
		line, direction, departure string
		stops                      int
		first, ceira, last         string
	}{
		// docs/seed/01: L1 Coimbra-B 0, Ceira 35, Serpins 77.
		{"L1", "OUTBOUND", "08:30:00", 32, "Coimbra-B 08:30", "Ceira 09:05", "Serpins 09:47"},
		// Inbound: Serpins 0, Ceira 77 − 35 = 42, Coimbra-B 77.
		{"L1", "INBOUND", "08:30:00", 32, "Serpins 08:30", "Ceira 09:12", "Coimbra-B 09:47"},
		{"L2", "OUTBOUND", "09:00:00", 32, "República 09:00", "Ceira 09:35", "Serpins 10:17"},
		{"L3", "INBOUND", "18:00:00", 9, "República 18:00", "", "Coimbra-B 18:16"},
	}
	for _, c := range cases {
		trip, err := s.StopSchedules(ctx, tripID(t, s, c.line, c.direction, c.departure))
		if err != nil {
			t.Fatal(err)
		}
		if len(trip.Stops) != c.stops {
			t.Fatalf("%s %s: %d stops", c.line, c.direction, len(trip.Stops))
		}
		label := func(stop StopSchedule) string {
			at, err := time.Parse(time.RFC3339, stop.ScheduledArrival)
			if err != nil {
				t.Fatal(err)
			}
			return stop.stopName + " " + at.Format("15:04")
		}
		ceira := ""
		for index, stop := range trip.Stops {
			if stop.SequenceOrder != index+1 || stop.Status != "SERVED" ||
				stop.ScheduledDeparture != stop.ScheduledArrival || stop.EstimatedArrival != stop.ScheduledArrival {
				t.Fatalf("%s %s: unexpected occurrence %+v", c.line, c.direction, stop)
			}
			if stop.stopName == "Ceira" {
				ceira = label(stop)
			}
		}
		if got := label(trip.Stops[0]); got != c.first {
			t.Errorf("%s %s first: %s", c.line, c.direction, got)
		}
		if ceira != c.ceira {
			t.Errorf("%s %s Ceira: %q", c.line, c.direction, ceira)
		}
		if got := label(trip.Stops[len(trip.Stops)-1]); got != c.last {
			t.Errorf("%s %s last: %s", c.line, c.direction, got)
		}
	}
}

func TestSeedStopSchedulesUsesLisbonTimeInSummer(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "core.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.SeedNetwork(ctx, time.Date(2027, 7, 14, 12, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedStopSchedules(ctx); err != nil {
		t.Fatal(err)
	}
	var arrival string
	if err := s.db.QueryRow(`SELECT s.scheduled_arrival FROM stop_schedules s
		JOIN trip_instances i ON i.id = s.trip_instance_id JOIN trip_templates t ON t.id = i.trip_template_id
		JOIN lines l ON l.id = t.line_id
		WHERE l.code = 'L1' AND t.direction = 'OUTBOUND' AND t.departure_time = '06:30:00'
			AND i.date = '2027-07-14' AND s.sequence_order = 1`).Scan(&arrival); err != nil {
		t.Fatal(err)
	}
	if arrival != "2027-07-14T05:30:00Z" {
		t.Fatalf("06:30 Lisbon summer time stored as %s", arrival)
	}
}

func TestSeedStopSchedulesIsIdempotentAndKeepsChanges(t *testing.T) {
	s, ctx := seededSchedules(t)
	var trips, rows, missing int
	if err := s.db.QueryRow(`SELECT (SELECT COUNT(*) FROM trip_instances), (SELECT COUNT(*) FROM stop_schedules),
		(SELECT COUNT(*) FROM trip_instances i WHERE NOT EXISTS
			(SELECT 1 FROM stop_schedules s WHERE s.trip_instance_id = i.id))`).Scan(&trips, &rows, &missing); err != nil {
		t.Fatal(err)
	}
	if trips == 0 || missing != 0 {
		t.Fatalf("%d trips, %d without stop schedules", trips, missing)
	}

	delayed := tripID(t, s, "L1", "OUTBOUND", "08:30:00")
	schedules, err := s.StopSchedules(ctx, delayed)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ApplyTripDelay(ctx, delayed, schedules.Stops[0].ID, 10); err != nil {
		t.Fatal(err)
	}
	if err := s.SeedStopSchedules(ctx); err != nil {
		t.Fatal(err)
	}
	var again int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM stop_schedules").Scan(&again); err != nil || again != rows {
		t.Fatalf("second seed changed the rows: %d -> %d (%v)", rows, again, err)
	}
	after, err := s.StopSchedules(ctx, delayed)
	if err != nil {
		t.Fatal(err)
	}
	if after.Status != "DELAYED" || after.Stops[0].EstimatedArrival == after.Stops[0].ScheduledArrival {
		t.Fatalf("second seed overwrote the delay: %+v", after.Stops[0])
	}
}
