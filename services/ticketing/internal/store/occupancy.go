package store

import (
	"context"
	"errors"
	"sync"
)

// ErrTripOccupancyNotFound indicates that no occupancy record exists for the requested trip instance.
var ErrTripOccupancyNotFound = errors.New("trip occupancy not found")

// TripOccupancy stores the raw occupancy counters for a dated trip instance (FR16, AM-02, AM-06).
type TripOccupancy struct {
	TripInstanceID   string
	CurrentOccupancy int
	MaxCapacity      int
}

// OccupancyReader reads raw occupancy counters for a trip instance.
type OccupancyReader interface {
	GetTripOccupancy(ctx context.Context, tripInstanceID string) (TripOccupancy, error)
}

// MemoryOccupancyStore is a thread-safe in-memory OccupancyReader used while SQLite persistence
// is not yet wired into the Ticketing service.
type MemoryOccupancyStore struct {
	mu      sync.RWMutex
	records map[string]TripOccupancy
}

// NewMemoryOccupancyStore creates a MemoryOccupancyStore populated with the given records.
func NewMemoryOccupancyStore(records ...TripOccupancy) *MemoryOccupancyStore {
	items := make(map[string]TripOccupancy, len(records))
	for _, record := range records {
		items[record.TripInstanceID] = record
	}
	return &MemoryOccupancyStore{records: items}
}

// GetTripOccupancy returns the occupancy record for tripInstanceID or ErrTripOccupancyNotFound.
func (s *MemoryOccupancyStore) GetTripOccupancy(ctx context.Context, tripInstanceID string) (TripOccupancy, error) {
	if err := ctx.Err(); err != nil {
		return TripOccupancy{}, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	record, ok := s.records[tripInstanceID]
	if !ok {
		return TripOccupancy{}, ErrTripOccupancyNotFound
	}
	return record, nil
}
