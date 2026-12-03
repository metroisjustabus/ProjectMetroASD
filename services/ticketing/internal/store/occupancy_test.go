package store

import (
	"context"
	"errors"
	"testing"
)

func TestMemoryOccupancyStore(t *testing.T) {
	want := TripOccupancy{
		TripInstanceID:   "trip-2026-12-02-L12-0805",
		CurrentOccupancy: 46,
		MaxCapacity:      50,
	}
	s := NewMemoryOccupancyStore(want)

	t.Run("returns existing trip occupancy", func(t *testing.T) {
		got, err := s.GetTripOccupancy(context.Background(), want.TripInstanceID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("returns ErrTripOccupancyNotFound for unknown trip", func(t *testing.T) {
		_, err := s.GetTripOccupancy(context.Background(), "trip-missing")
		if !errors.Is(err, ErrTripOccupancyNotFound) {
			t.Errorf("got error %v, want ErrTripOccupancyNotFound", err)
		}
	})

	t.Run("respects cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := s.GetTripOccupancy(ctx, want.TripInstanceID)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("got error %v, want context.Canceled", err)
		}
	})
}
