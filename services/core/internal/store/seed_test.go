package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestSeedPreservesTripIdentityAndChanges(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "core test.db")
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err := s.SeedNetwork(ctx, now); err != nil {
		t.Fatal(err)
	}
	before, err := s.Trips(ctx, "2026-12-04", "")
	if err != nil || len(before) != 236 {
		t.Fatalf("first seed: %d trips, %v", len(before), err)
	}
	tripID := before[0].ID
	if _, err := s.db.ExecContext(ctx, "UPDATE trip_instances SET status = 'DELAYED', delay_minutes = 5 WHERE id = ?", tripID); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { reopened.Close() })
	if err := reopened.SeedNetwork(ctx, now); err != nil {
		t.Fatal(err)
	}
	after, err := reopened.Trips(ctx, "2026-12-04", "")
	if err != nil || len(after) != len(before) {
		t.Fatalf("second seed: %d trips, %v", len(after), err)
	}
	for index, trip := range after {
		if trip.ID != before[index].ID {
			t.Fatalf("trip ID changed: %s, %s", before[index].ID, trip.ID)
		}
	}
	if after[0].Status != "DELAYED" {
		t.Fatalf("second seed overwrote status for %s", tripID)
	}
}
