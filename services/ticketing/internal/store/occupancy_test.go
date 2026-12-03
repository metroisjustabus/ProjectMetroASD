package store

import (
	"context"
	"testing"
	"time"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/domain"
)

func occ(t *testing.T, s *Store, trip string) Occupancy {
	t.Helper()
	o, err := s.GetOccupancy(context.Background(), trip)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestUnknownTripHasZeroOccupancy(t *testing.T) {
	s := newTestStore(t)
	o := occ(t, s, "nobody")
	if o.CurrentOccupancy != 0 || o.MaxCapacity != 80 || o.Remaining != 80 || o.Status != domain.OccupancyLow || o.UpdatedAt != nil {
		t.Fatalf("%+v", o)
	}
}

// TO-03: ACCEPTED counts once; DUPLICATE, REJECTED and a replay do not.
func TestOccupancyFollowsValidations(t *testing.T) {
	s := newTestStore(t)
	a, b := buy(t, s, "T2"), buy(t, s, "T3")

	validate(s, a.ID, "trip-1", "k1", now)                     // ACCEPTED
	validate(s, a.ID, "trip-1", "k1", now)                     // replay
	validate(s, a.ID, "trip-1", "k2", now)                     // DUPLICATE
	validate(s, b.ID, "trip-1", "late", now.Add(48*time.Hour)) // REJECTED (expired)
	if o := occ(t, s, "trip-1"); o.CurrentOccupancy != 1 || o.Remaining != 79 || o.UpdatedAt == nil {
		t.Fatalf("after 1 accepted: %+v", o)
	}
	validate(s, b.ID, "trip-1", "k3", now) // second passenger ACCEPTED
	if o := occ(t, s, "trip-1"); o.CurrentOccupancy != 2 {
		t.Fatalf("after 2 accepted: %+v", o)
	}
	if o := occ(t, s, "trip-2"); o.CurrentOccupancy != 0 {
		t.Fatalf("other trip changed: %+v", o)
	}
}

func TestManualAdjustmentAndFullTrip(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	o, err := s.SetManualAdjustment(ctx, "trip-1", 71, now)
	if err != nil || o.CurrentOccupancy != 71 || o.Status != domain.OccupancyMedium {
		t.Fatalf("o=%+v err=%v", o, err)
	}
	tk := buy(t, s, "T4")
	v, _, err := validate(s, tk.ID, "trip-1", "k1", now) // 72 -> FULL, still accepted (TV-06)
	if err != nil || v.Status != domain.ValidationAccepted || !v.TripFull {
		t.Fatalf("v=%+v err=%v", v, err)
	}
	if replay, _, _ := validate(s, tk.ID, "trip-1", "k1", now); !replay.TripFull {
		t.Fatal("replay lost trip_full")
	}
	if o := occ(t, s, "trip-1"); o.CurrentOccupancy != 72 || o.Status != domain.OccupancyFull || o.ManualAdjustment != 71 {
		t.Fatalf("%+v", o)
	}
	if o, _ := s.SetManualAdjustment(ctx, "trip-1", -50, now); o.CurrentOccupancy != 0 || o.Status != domain.OccupancyLow {
		t.Fatalf("negative adjustment not clamped: %+v", o)
	}
	if o, _ := s.SetManualAdjustment(ctx, "trip-1", 500, now); o.CurrentOccupancy != 80 || o.Remaining != 0 {
		t.Fatalf("adjustment above max not clamped: %+v", o)
	}
}

func TestOccupancyConfigAndBatch(t *testing.T) {
	s := newTestStore(t)
	s.SetOccupancyConfig(OccupancyConfig{DefaultMaxCapacity: 10, Thresholds: domain.Thresholds{MediumPct: 30, FullPct: 60}})
	s.SetManualAdjustment(context.Background(), "trip-1", 3, now)
	list, err := s.GetOccupancies(context.Background(), []string{"trip-1", "trip-2"})
	if err != nil || len(list) != 2 {
		t.Fatal(err)
	}
	if list[0].MaxCapacity != 10 || list[0].Status != domain.OccupancyMedium || list[1].CurrentOccupancy != 0 {
		t.Fatalf("%+v", list)
	}
}
