package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/domain"
)

// OccupancyConfig holds the defaults of spec 005 (env DEFAULT_MAX_CAPACITY,
// OCCUPANCY_MEDIUM_PCT / OCCUPANCY_MEDIUM_THRESHOLD, OCCUPANCY_FULL_PCT / OCCUPANCY_FULL_THRESHOLD).
type OccupancyConfig struct {
	DefaultMaxCapacity int
	Thresholds         domain.Thresholds
}

// DefaultOccupancyConfig: 80 places, 50 % / 90 % (AM-06, AM-07).
var DefaultOccupancyConfig = OccupancyConfig{DefaultMaxCapacity: 80, Thresholds: domain.DefaultThresholds}

// SetOccupancyConfig replaces the defaults; call it before serving requests.
func (s *Store) SetOccupancyConfig(c OccupancyConfig) { s.occ = c }

// Occupancy is a trip_occupancy row as returned by the API (FR15, FR16).
type Occupancy struct {
	TripInstanceID   string
	CurrentOccupancy int
	MaxCapacity      int
	Remaining        int
	Status           string
	ManualAdjustment int
	UpdatedAt        *time.Time // nil for a trip with no row yet
}

func (s *Store) emptyOccupancy(trip string) Occupancy {
	return Occupancy{TripInstanceID: trip, MaxCapacity: s.occ.DefaultMaxCapacity,
		Remaining: s.occ.DefaultMaxCapacity, Status: domain.OccupancyLow}
}

func scanOccupancy(scan func(dest ...any) error) (Occupancy, error) {
	var o Occupancy
	var updated string
	if err := scan(&o.TripInstanceID, &o.CurrentOccupancy, &o.MaxCapacity, &o.Status,
		&o.ManualAdjustment, &updated); err != nil {
		return o, err
	}
	t, err := parseTime(updated)
	if err != nil {
		return o, err
	}
	o.UpdatedAt = &t
	o.Remaining = o.MaxCapacity - o.CurrentOccupancy
	return o, nil
}

const occupancySelect = `SELECT trip_instance_id, current_occupancy, max_capacity, status,
	manual_adjustment, updated_at FROM trip_occupancy`

func (s *Store) getOccupancy(ctx context.Context, q queryer, trip string) (Occupancy, bool, error) {
	o, err := scanOccupancy(q.QueryRowContext(ctx, occupancySelect+" WHERE trip_instance_id = ?", trip).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		empty := s.emptyOccupancy(trip)
		capacity, err := knownCapacity(ctx, q, trip)
		if capacity > 0 {
			empty.MaxCapacity = capacity
			empty.Remaining = capacity
		}
		return empty, false, err
	}
	return o, err == nil, err
}

// GetOccupancy returns a trip's occupancy; an unknown trip has zero occupancy and LOW (TO-04).
func (s *Store) GetOccupancy(ctx context.Context, trip string) (Occupancy, error) {
	o, _, err := s.getOccupancy(ctx, s.db, trip)
	return o, err
}

// GetOccupancies returns the occupancy of each trip, in the order asked.
func (s *Store) GetOccupancies(ctx context.Context, trips []string) ([]Occupancy, error) {
	out := make([]Occupancy, 0, len(trips))
	for _, trip := range trips {
		o, err := s.GetOccupancy(ctx, trip)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, nil
}

// recomputeOccupancy recalculates a trip inside the caller's transaction from the number of
// ACCEPTED validations plus the manual adjustment (no drifting counter, TO-03), and upserts it.
func (s *Store) recomputeOccupancy(ctx context.Context, tx *sql.Tx, trip string, manual *int, now time.Time) (Occupancy, error) {
	o, _, err := s.getOccupancy(ctx, tx, trip)
	if err != nil {
		return o, err
	}
	capacity, err := knownCapacity(ctx, tx, trip)
	if err != nil {
		return o, err
	}
	if capacity > 0 {
		o.MaxCapacity = capacity
	}
	if manual != nil {
		o.ManualAdjustment = *manual
	}
	var accepted int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM ticket_validations
		WHERE trip_instance_id = ? AND status = 'ACCEPTED'`, trip).Scan(&accepted); err != nil {
		return o, err
	}
	o.CurrentOccupancy, o.Status = domain.Occupancy(accepted, o.ManualAdjustment, o.MaxCapacity, s.occ.Thresholds)
	o.Remaining = o.MaxCapacity - o.CurrentOccupancy
	ts := now.UTC().Truncate(time.Second)
	o.UpdatedAt = &ts
	_, err = tx.ExecContext(ctx, `INSERT INTO trip_occupancy
		(id, trip_instance_id, current_occupancy, max_capacity, status, manual_adjustment, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(trip_instance_id) DO UPDATE SET current_occupancy = excluded.current_occupancy,
		  max_capacity = excluded.max_capacity, status = excluded.status, manual_adjustment = excluded.manual_adjustment,
		  updated_at = excluded.updated_at`,
		uuid.NewString(), trip, o.CurrentOccupancy, o.MaxCapacity, o.Status, o.ManualAdjustment, formatTime(ts))
	return o, err
}

// SetManualAdjustment sets the STAFF correction of a trip and recomputes it (TO-05).
func (s *Store) SetManualAdjustment(ctx context.Context, trip string, manual int, now time.Time) (Occupancy, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Occupancy{}, err
	}
	defer tx.Rollback()
	o, err := s.recomputeOccupancy(ctx, tx, trip, &manual, now)
	if err != nil {
		return o, err
	}
	return o, tx.Commit()
}
