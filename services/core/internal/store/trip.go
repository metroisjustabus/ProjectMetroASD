package store

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/jlduni/projectmetroasd/services/core/internal/domain"
)

// ErrTripNotFound indicates that no dated trip instance exists for the requested ID.
var ErrTripNotFound = errors.New("trip instance not found")

// TripReader reads dated trip instances and operational disruptions for trip projection (FR5).
type TripReader interface {
	GetTripInstance(ctx context.Context, tripInstanceID string) (domain.TripInstance, error)
	ListActiveDisruptions(ctx context.Context) ([]domain.Disruption, error)
}

// SQLiteTripReader reads the trip and its persisted stop times from SQLite (FR5, FR6).
// The existing FR5 example is a fallback for a trip without persisted stop schedules.
type SQLiteTripReader struct {
	network *Store
	demo    *MemoryTripStore
}

func NewSQLiteTripReader(network *Store) *SQLiteTripReader {
	return &SQLiteTripReader{network: network, demo: NewSeededTripStore()}
}

func (s *SQLiteTripReader) GetTripInstance(ctx context.Context, id string) (domain.TripInstance, error) {
	schedules, err := s.network.StopSchedules(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return domain.TripInstance{}, ErrTripNotFound
	}
	if err != nil {
		return domain.TripInstance{}, err
	}
	trip := domain.TripInstance{TripInstanceID: schedules.TripInstanceID, LineID: schedules.lineCode, MaxCapacity: schedules.MaxCapacity}
	if schedules.Status == "DELAYED" {
		trip.DelayMinutes = schedules.DelayMinutes
	}
	if effect := schedules.Disruption; effect != nil {
		trip.OperationalDisruption = &domain.ProjectedDisruption{
			Type: domain.DisruptionType(effect.Type), Message: effect.description,
		}
		if effect.destinationLineCode != "" {
			trip.OperationalDisruption.DivertedToLine = &effect.destinationLineCode
		}
	}
	for _, schedule := range schedules.Stops {
		planned, err := time.Parse(time.RFC3339, schedule.ScheduledArrival)
		if err != nil {
			return domain.TripInstance{}, err
		}
		estimated, err := time.Parse(time.RFC3339, schedule.EstimatedArrival)
		if err != nil {
			return domain.TripInstance{}, err
		}
		trip.Stops = append(trip.Stops, domain.ScheduledStop{
			StopID: schedule.StopID, Name: schedule.stopName,
			ScheduledArrivalUTC: planned, EstimatedArrivalUTC: &estimated,
			NotServed: schedule.Status != "SERVED", ServiceEffect: domain.StopStatus(schedule.ServiceEffect),
		})
	}
	if len(trip.Stops) > 0 {
		return trip, nil
	}
	demo, err := s.demo.GetTripInstance(ctx, id)
	if errors.Is(err, ErrTripNotFound) {
		return trip, nil
	}
	if err != nil {
		return domain.TripInstance{}, err
	}
	trip.Stops = demo.Stops
	return trip, nil
}

func (s *SQLiteTripReader) ListActiveDisruptions(ctx context.Context) ([]domain.Disruption, error) {
	return s.demo.ListActiveDisruptions(ctx)
}

// MemoryTripStore is a thread-safe in-memory TripReader used while SQLite persistence
// is not yet wired into the Core service.
type MemoryTripStore struct {
	mu          sync.RWMutex
	trips       map[string]domain.TripInstance
	disruptions []domain.Disruption
}

// NewMemoryTripStore creates a MemoryTripStore populated with the given trips and disruptions.
func NewMemoryTripStore(trips []domain.TripInstance, disruptions []domain.Disruption) *MemoryTripStore {
	tripMap := make(map[string]domain.TripInstance, len(trips))
	for _, trip := range trips {
		tripMap[trip.TripInstanceID] = cloneTripInstance(trip)
	}
	disruptionCopy := make([]domain.Disruption, len(disruptions))
	for i, d := range disruptions {
		disruptionCopy[i] = cloneDisruption(d)
	}
	return &MemoryTripStore{
		trips:       tripMap,
		disruptions: disruptionCopy,
	}
}

// GetTripInstance returns the dated trip instance for tripInstanceID or ErrTripNotFound.
func (s *MemoryTripStore) GetTripInstance(ctx context.Context, tripInstanceID string) (domain.TripInstance, error) {
	if err := ctx.Err(); err != nil {
		return domain.TripInstance{}, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	trip, ok := s.trips[tripInstanceID]
	if !ok {
		return domain.TripInstance{}, ErrTripNotFound
	}
	return cloneTripInstance(trip), nil
}

// ListActiveDisruptions returns active disruptions stored in memory (MI-04).
func (s *MemoryTripStore) ListActiveDisruptions(ctx context.Context) ([]domain.Disruption, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	var active []domain.Disruption
	for _, d := range s.disruptions {
		if d.Status == domain.DisruptionStateActive {
			active = append(active, cloneDisruption(d))
		}
	}
	return active, nil
}

func cloneTripInstance(t domain.TripInstance) domain.TripInstance {
	stops := make([]domain.ScheduledStop, len(t.Stops))
	copy(stops, t.Stops)
	t.Stops = stops
	return t
}

func cloneDisruption(d domain.Disruption) domain.Disruption {
	if len(d.SkippedStopIDs) > 0 {
		skipped := make([]string, len(d.SkippedStopIDs))
		copy(skipped, d.SkippedStopIDs)
		d.SkippedStopIDs = skipped
	}
	if len(d.ReplacementStops) > 0 {
		replacements := make([]domain.ScheduledStop, len(d.ReplacementStops))
		copy(replacements, d.ReplacementStops)
		d.ReplacementStops = replacements
	}
	return d
}
