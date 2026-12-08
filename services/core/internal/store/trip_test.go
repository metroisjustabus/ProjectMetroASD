package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jlduni/projectmetroasd/services/core/internal/domain"
)

func TestMemoryTripStore(t *testing.T) {
	trip := domain.TripInstance{
		TripInstanceID: "trip-2026-12-02-L12-0805",
		LineID:         "L12",
		Stops: []domain.ScheduledStop{
			{
				StopID:              "S01",
				Name:                "Estação Central",
				ScheduledArrivalUTC: time.Date(2026, 12, 2, 8, 5, 0, 0, time.UTC),
			},
		},
	}
	active := domain.Disruption{
		ID:             "DIS-1",
		Type:           domain.DisruptionTypeDelay,
		Scope:          domain.DisruptionScopeTrip,
		Status:         domain.DisruptionStateActive,
		TripInstanceID: trip.TripInstanceID,
		DelayMinutes:   10,
		Message:        "Traffic congestion on Avenida Central",
	}
	resolved := domain.Disruption{
		ID:             "DIS-2",
		Type:           domain.DisruptionTypeDelay,
		Scope:          domain.DisruptionScopeTrip,
		Status:         domain.DisruptionStateResolved,
		TripInstanceID: trip.TripInstanceID,
		DelayMinutes:   5,
		Message:        "Resolved",
	}

	s := NewMemoryTripStore([]domain.TripInstance{trip}, []domain.Disruption{active, resolved})

	t.Run("returns stored trip instance", func(t *testing.T) {
		got, err := s.GetTripInstance(context.Background(), trip.TripInstanceID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.TripInstanceID != trip.TripInstanceID || len(got.Stops) != 1 {
			t.Errorf("got %+v, want %+v", got, trip)
		}
	})

	t.Run("returns ErrTripNotFound for unknown trip", func(t *testing.T) {
		_, err := s.GetTripInstance(context.Background(), "missing-trip")
		if !errors.Is(err, ErrTripNotFound) {
			t.Errorf("got error %v, want ErrTripNotFound", err)
		}
	})

	t.Run("lists only active disruptions", func(t *testing.T) {
		got, err := s.ListActiveDisruptions(context.Background())
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 1 || got[0].ID != active.ID {
			t.Errorf("got %+v, want only %s", got, active.ID)
		}
	})

	t.Run("respects cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		if _, err := s.GetTripInstance(ctx, trip.TripInstanceID); !errors.Is(err, context.Canceled) {
			t.Errorf("GetTripInstance error = %v, want context.Canceled", err)
		}
		if _, err := s.ListActiveDisruptions(ctx); !errors.Is(err, context.Canceled) {
			t.Errorf("ListActiveDisruptions error = %v, want context.Canceled", err)
		}
	})
}
