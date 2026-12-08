package store

import (
	"context"
	"database/sql"
	"errors"
	"sync"

	"github.com/jlduni/projectmetroasd/services/core/internal/domain"
)

// ErrTripNotFound indicates that no dated trip instance exists for the requested ID.
var ErrTripNotFound = errors.New("trip instance not found")

// TripReader reads dated trip instances and operational disruptions for trip projection (FR5).
type TripReader interface {
	GetTripInstance(ctx context.Context, tripInstanceID string) (domain.TripInstance, error)
	ListActiveDisruptions(ctx context.Context) ([]domain.Disruption, error)
}

// SQLiteTripReader reads trip identity from SQLite (FR5, NFR4). The existing
// FR5 example supplies stop times until issue #26 persists stop schedules.
type SQLiteTripReader struct {
	network *Store
	demo    *MemoryTripStore
}

func NewSQLiteTripReader(network *Store) *SQLiteTripReader {
	return &SQLiteTripReader{network: network, demo: NewSeededTripStore()}
}

func (s *SQLiteTripReader) GetTripInstance(ctx context.Context, id string) (domain.TripInstance, error) {
	var trip domain.TripInstance
	err := s.network.db.QueryRowContext(ctx, `SELECT i.id, l.code
		FROM trip_instances i
		JOIN trip_templates t ON t.id = i.trip_template_id
		JOIN lines l ON l.id = t.line_id
		WHERE i.id = ?`, id).Scan(&trip.TripInstanceID, &trip.LineID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.TripInstance{}, ErrTripNotFound
	}
	if err != nil {
		return domain.TripInstance{}, err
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
