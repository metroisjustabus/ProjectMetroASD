package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/domain"
)

// ValidationRequest is one validation attempt at the door of a bus (FR13).
type ValidationRequest struct {
	TicketID       string
	TripInstanceID string
	StopID         *string
	IdempotencyKey string
}

// Validation is a stored row plus response-only fields.
type Validation struct {
	ID                  string
	TicketID            string
	TripInstanceID      string
	StopID              *string
	ValidationTimestamp time.Time
	Status              string
	RemainingJourneys   *int   // ticket's journeys right after this operation (stored, TV-03)
	Reason              string // response only (D9); recomputed on replay from the stored row
	TripFull            bool   // TV-06: trip occupancy was FULL at this operation (stored, TV-03)
}

func validationHash(r ValidationRequest) string {
	stop := "\x00"
	if r.StopID != nil {
		stop = *r.StopID
	}
	sum := sha256.Sum256([]byte(r.TicketID + "|" + r.TripInstanceID + "|" + stop))
	return hex.EncodeToString(sum[:])
}

// ValidateTicket validates a ticket idempotently in one BEGIN IMMEDIATE transaction
// (NFR3, AGENTS.md section 4.3): reading the ticket, deciding, decrementing remaining_journeys
// and inserting the validation row are atomic. Same key + same payload returns the stored row
// with replayed=true; a different payload returns ErrConflict; an unknown ticket ErrNotFound.
func (s *Store) ValidateTicket(ctx context.Context, r ValidationRequest, now time.Time) (v Validation, replayed bool, err error) {
	for attempt := 0; attempt < 3; attempt++ {
		v, replayed, err = s.validateOnce(ctx, r, now)
		if !isUniqueViolation(err) {
			return v, replayed, err
		}
	}
	return v, replayed, err
}

func (s *Store) validateOnce(ctx context.Context, r ValidationRequest, now time.Time) (Validation, bool, error) {
	hash := validationHash(r)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Validation{}, false, err
	}
	defer tx.Rollback()

	// 1. Replay or conflict.
	existing, found, err := lookupValidation(ctx, tx, r.IdempotencyKey, hash)
	if err != nil || found {
		return existing, found, err
	}

	// 2. Ticket.
	t, err := getTicket(ctx, tx, r.TicketID)
	if err != nil {
		return Validation{}, false, err
	}

	// 3. Decision (AM-05: an ACCEPTED validation on the same trip makes this a DUPLICATE).
	var accepted int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM ticket_validations
		WHERE ticket_id = ? AND trip_instance_id = ? AND status = 'ACCEPTED'`,
		r.TicketID, r.TripInstanceID).Scan(&accepted); err != nil {
		return Validation{}, false, err
	}
	d := domain.Validate(t, accepted > 0, now)

	// 4. Consume one journey inside the same transaction (FR12: 0 left -> EXPIRED).
	remaining := t.RemainingJourneys
	if d.Status == domain.ValidationAccepted && t.RemainingJourneys != nil {
		res, err := tx.ExecContext(ctx, `UPDATE passenger_tickets
			SET remaining_journeys = remaining_journeys - 1,
			    status = CASE WHEN remaining_journeys - 1 = 0 THEN 'EXPIRED' ELSE status END
			WHERE id = ? AND remaining_journeys > 0`, t.ID)
		if err != nil {
			return Validation{}, false, err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			d = domain.Decision{Status: domain.ValidationRejected, Reason: domain.ReasonNoJourneysLeft}
		} else {
			left := *t.RemainingJourneys - 1
			remaining = &left
		}
	}

	// 5. Store the row with its idempotency key; UNIQUE violation -> caller retries as a replay.
	v := Validation{
		ID:                  uuid.NewString(),
		TicketID:            r.TicketID,
		TripInstanceID:      r.TripInstanceID,
		StopID:              r.StopID,
		ValidationTimestamp: now.UTC().Truncate(time.Second),
		Status:              d.Status,
		RemainingJourneys:   remaining,
		Reason:              d.Reason,
	}
	var stop, left any
	if r.StopID != nil {
		stop = *r.StopID
	}
	if remaining != nil {
		left = *remaining
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO ticket_validations
		(id, ticket_id, trip_instance_id, stop_id, validation_timestamp, idempotency_key, request_hash,
		 remaining_journeys_after, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		v.ID, v.TicketID, v.TripInstanceID, stop, formatTime(v.ValidationTimestamp),
		r.IdempotencyKey, hash, left, v.Status); err != nil {
		return Validation{}, false, err
	}

	// 6. Occupancy is recomputed after the row exists, in the same transaction (spec 005, TO-03);
	// trip_full is stored so a replay returns the original value (TV-03, PR #52 review).
	if d.Status == domain.ValidationAccepted {
		if v.TripFull, err = s.onAccepted(ctx, tx, r.TripInstanceID, now); err != nil {
			return Validation{}, false, err
		}
		if v.TripFull {
			if _, err := tx.ExecContext(ctx, `UPDATE ticket_validations SET trip_full = 1 WHERE id = ?`, v.ID); err != nil {
				return Validation{}, false, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return Validation{}, false, err
	}
	return v, false, nil
}

// queryRower is satisfied by *sql.DB and *sql.Tx.
type queryRower interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// lookupValidation returns the stored validation for key: found=true when the payload matches
// (replay), ErrConflict when the key was used with a different payload (TV-03).
func lookupValidation(ctx context.Context, q queryRower, key, hash string) (Validation, bool, error) {
	var storedHash string
	v, err := scanValidation(q.QueryRowContext(ctx, validationSelect+` WHERE v.idempotency_key = ?`, key).Scan,
		&storedHash)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return Validation{}, false, nil
	case err != nil:
		return Validation{}, false, err
	case storedHash != hash:
		return Validation{}, false, ErrConflict
	}
	return v, true, nil
}

// FindValidation looks up a validation by its Idempotency-Key before any outside call, so a
// replay returns the original response even if Core now answers differently (TV-03, PR #51).
// It returns found=false when the key is new and ErrConflict for a different payload.
func (s *Store) FindValidation(ctx context.Context, r ValidationRequest) (Validation, bool, error) {
	return lookupValidation(ctx, s.db, r.IdempotencyKey, validationHash(r))
}

// onAccepted recomputes the trip occupancy inside the validation transaction (spec 005, TO-03)
// and reports whether the trip is FULL (TV-06: the validation is still accepted).
func (s *Store) onAccepted(ctx context.Context, tx *sql.Tx, trip string, now time.Time) (bool, error) {
	o, err := s.recomputeOccupancy(ctx, tx, trip, nil, now)
	return o.Status == domain.OccupancyFull, err
}

// validationSelect reads the stored row, including the journeys left right after it, so a
// replay returns the original response and not the ticket's current state (TV-03).
const validationSelect = `SELECT v.id, v.ticket_id, v.trip_instance_id, v.stop_id,
	v.validation_timestamp, v.status, v.remaining_journeys_after, v.trip_full, v.request_hash
	FROM ticket_validations v`

func scanValidation(scan func(dest ...any) error, hash *string) (Validation, error) {
	var v Validation
	var stop sql.NullString
	var ts string
	var remaining sql.NullInt64
	if err := scan(&v.ID, &v.TicketID, &v.TripInstanceID, &stop, &ts, &v.Status, &remaining, &v.TripFull, hash); err != nil {
		return v, err
	}
	var err error
	if v.ValidationTimestamp, err = parseTime(ts); err != nil {
		return v, err
	}
	v.StopID, v.RemainingJourneys = strPtr(stop), intPtr(remaining)
	if v.Status == domain.ValidationRejected {
		// D9: the reason is not stored; recompute it from the journeys left at that moment.
		v.Reason = domain.ReasonExpired
		if v.RemainingJourneys != nil && *v.RemainingJourneys == 0 {
			v.Reason = domain.ReasonNoJourneysLeft
		}
	}
	return v, nil
}

// ListValidations returns validations of a ticket or of a trip instance, newest first (FR14).
func (s *Store) ListValidations(ctx context.Context, ticketID, tripInstanceID string) ([]Validation, error) {
	where, arg := " WHERE v.ticket_id = ?", ticketID
	if ticketID == "" {
		where, arg = " WHERE v.trip_instance_id = ?", tripInstanceID
	}
	rows, err := s.db.QueryContext(ctx, validationSelect+where+" ORDER BY v.validation_timestamp DESC, v.id", arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Validation{}
	for rows.Next() {
		var hash string
		v, err := scanValidation(rows.Scan, &hash)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// MarkTripKnown records a trip instance confirmed by Core (cache used when Core is down, D11).
func (s *Store) MarkTripKnown(ctx context.Context, tripInstanceID string, now time.Time) error {
	return s.MarkTripKnownCapacity(ctx, tripInstanceID, 0, now)
}

// FR15/FR16: cache only positive capacities; a published trip's capacity is immutable.
func (s *Store) MarkTripKnownCapacity(ctx context.Context, trip string, capacity int, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var value any
	if capacity > 0 {
		value = capacity
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO known_trips(trip_instance_id,confirmed_at,max_capacity) VALUES(?,?,?)
	ON CONFLICT(trip_instance_id) DO UPDATE SET confirmed_at=excluded.confirmed_at,
	max_capacity=COALESCE(known_trips.max_capacity,excluded.max_capacity)`, trip, formatTime(now), value)
	if err != nil {
		return err
	}
	// Correct an old default capacity without fabricating a new observation timestamp.
	if capacity > 0 {
		o, found, err := s.getOccupancy(ctx, tx, trip)
		if err != nil {
			return err
		}
		known, err := knownCapacity(ctx, tx, trip)
		if err != nil {
			return err
		}
		if found && known > 0 && o.MaxCapacity != known {
			if _, err = s.recomputeOccupancy(ctx, tx, trip, nil, *o.UpdatedAt); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func knownCapacity(ctx context.Context, q queryer, trip string) (int, error) {
	var cap sql.NullInt64
	err := q.QueryRowContext(ctx, "SELECT max_capacity FROM known_trips WHERE trip_instance_id=?", trip).Scan(&cap)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return int(cap.Int64), err
}
func (s *Store) KnownCapacity(ctx context.Context, trip string) (int, error) {
	return knownCapacity(ctx, s.db, trip)
}

// IsTripKnown reports whether Core confirmed this trip instance before.
func (s *Store) IsTripKnown(ctx context.Context, tripInstanceID string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM known_trips WHERE trip_instance_id = ?`,
		tripInstanceID).Scan(&n)
	return n > 0, err
}
