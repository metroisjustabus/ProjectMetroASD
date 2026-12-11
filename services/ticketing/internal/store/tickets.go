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

// ListTicketTypes returns the catalogue ordered by code (public, IN-02).
func (s *Store) ListTicketTypes(ctx context.Context) ([]domain.TicketType, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, code, name, price_cents, validity_hours,
		max_journeys, line_restriction_id, conditions FROM ticket_types ORDER BY code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.TicketType{}
	for rows.Next() {
		var tt domain.TicketType
		var maxJ sql.NullInt64
		var restriction, conditions sql.NullString
		if err := rows.Scan(&tt.ID, &tt.Code, &tt.Name, &tt.PriceCents, &tt.ValidityHours,
			&maxJ, &restriction, &conditions); err != nil {
			return nil, err
		}
		tt.MaxJourneys, tt.LineRestrictionID, tt.Conditions = intPtr(maxJ), strPtr(restriction), strPtr(conditions)
		out = append(out, tt)
	}
	return out, rows.Err()
}

// purchaseHash identifies the payload bound to an Idempotency-Key (NFR3).
func purchaseHash(userID, ticketTypeID string) string {
	sum := sha256.Sum256([]byte(userID + "|" + ticketTypeID))
	return hex.EncodeToString(sum[:])
}

// PurchaseTicket buys a ticket idempotently (FR10, NFR3, AGENTS.md section 4).
// The key is stored with a UNIQUE constraint in the same transaction as the ticket. Same user +
// key + payload returns the original ticket with replayed=true; a different payload or user
// returns ErrConflict; an unknown type returns ErrNotFound.
func (s *Store) PurchaseTicket(ctx context.Context, userID, ticketTypeID, key string, now time.Time) (t domain.Ticket, replayed bool, err error) {
	for attempt := 0; attempt < 3; attempt++ {
		t, replayed, err = s.purchaseOnce(ctx, userID, ticketTypeID, key, now)
		if !isUniqueViolation(err) {
			return t, replayed, err
		}
		// A concurrent request with the same key committed first: read its result.
	}
	return t, replayed, err
}

func (s *Store) purchaseOnce(ctx context.Context, userID, ticketTypeID, key string, now time.Time) (domain.Ticket, bool, error) {
	hash := purchaseHash(userID, ticketTypeID)
	tx, err := s.db.BeginTx(ctx, nil) // BEGIN IMMEDIATE (see Open)
	if err != nil {
		return domain.Ticket{}, false, err
	}
	defer tx.Rollback()

	var storedUser, storedHash, ticketID string
	err = tx.QueryRowContext(ctx, `SELECT user_id, request_hash, ticket_id FROM purchase_requests
		WHERE idempotency_key = ?`, key).Scan(&storedUser, &storedHash, &ticketID)
	switch {
	case err == nil:
		if storedUser != userID || storedHash != hash {
			return domain.Ticket{}, false, ErrConflict
		}
		t, err := getTicket(ctx, tx, ticketID)
		return t, true, err
	case !errors.Is(err, sql.ErrNoRows):
		return domain.Ticket{}, false, err
	}

	tt, err := getTicketType(ctx, tx, ticketTypeID)
	if err != nil {
		return domain.Ticket{}, false, err
	}
	t := domain.NewTicket(uuid.NewString(), userID, tt, now)
	if _, err := tx.ExecContext(ctx, `INSERT INTO passenger_tickets
		(id, user_id, ticket_type_id, purchase_timestamp, valid_until, remaining_journeys, status)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.UserID, t.TicketTypeID, formatTime(t.PurchaseTimestamp), formatTime(t.ValidUntil),
		nullableInt(t.RemainingJourneys), t.Status); err != nil {
		return domain.Ticket{}, false, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO purchase_requests
		(idempotency_key, user_id, request_hash, ticket_id, created_at) VALUES (?, ?, ?, ?, ?)`,
		key, userID, hash, t.ID, formatTime(now)); err != nil {
		return domain.Ticket{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Ticket{}, false, err
	}
	return t, false, nil
}

type queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func getTicketType(ctx context.Context, q queryer, id string) (domain.TicketType, error) {
	var tt domain.TicketType
	var maxJ sql.NullInt64
	var restriction, conditions sql.NullString
	err := q.QueryRowContext(ctx, `SELECT id, code, name, price_cents, validity_hours, max_journeys,
		line_restriction_id, conditions FROM ticket_types WHERE id = ?`, id).Scan(
		&tt.ID, &tt.Code, &tt.Name, &tt.PriceCents, &tt.ValidityHours, &maxJ, &restriction, &conditions)
	if errors.Is(err, sql.ErrNoRows) {
		return tt, ErrNotFound
	}
	tt.MaxJourneys, tt.LineRestrictionID, tt.Conditions = intPtr(maxJ), strPtr(restriction), strPtr(conditions)
	return tt, err
}

const ticketSelect = `SELECT p.id, p.user_id, p.ticket_type_id, t.code, t.name, t.price_cents,
	p.purchase_timestamp, p.valid_until, p.remaining_journeys, p.status
	FROM passenger_tickets p JOIN ticket_types t ON t.id = p.ticket_type_id`

func scanTicket(scan func(dest ...any) error) (domain.Ticket, error) {
	var t domain.Ticket
	var purchased, until string
	var remaining sql.NullInt64
	if err := scan(&t.ID, &t.UserID, &t.TicketTypeID, &t.TicketTypeCode, &t.TicketTypeName,
		&t.PriceCents, &purchased, &until, &remaining, &t.Status); err != nil {
		return t, err
	}
	var err error
	if t.PurchaseTimestamp, err = parseTime(purchased); err != nil {
		return t, err
	}
	if t.ValidUntil, err = parseTime(until); err != nil {
		return t, err
	}
	t.RemainingJourneys = intPtr(remaining)
	return t, nil
}

func getTicket(ctx context.Context, q queryer, id string) (domain.Ticket, error) {
	t, err := scanTicket(q.QueryRowContext(ctx, ticketSelect+" WHERE p.id = ?", id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return t, ErrNotFound
	}
	return t, err
}

// ListUserTickets returns only userID's tickets, newest first (FR11, AGENTS.md section 6).
func (s *Store) ListUserTickets(ctx context.Context, userID string) ([]domain.Ticket, error) {
	rows, err := s.db.QueryContext(ctx, ticketSelect+
		" WHERE p.user_id = ? ORDER BY p.purchase_timestamp DESC, p.id", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Ticket{}
	for rows.Next() {
		t, err := scanTicket(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// ExpiredTicket is a ticket that ExpireTickets turned from ACTIVE to EXPIRED (spec 024, TE-02).
type ExpiredTicket struct {
	ID     string
	UserID string
}

// ExpireTickets persists EXPIRED for tickets past valid_until or with no journeys left (FR12) and
// returns the tickets it changed. One statement (UPDATE … RETURNING), so a ticket is returned by
// exactly one run and the caller publishes TicketExpired once per ticket (spec 024, TE-02).
// Safe to run any number of times; it never deletes rows (MI-07).
func (s *Store) ExpireTickets(ctx context.Context, now time.Time) ([]ExpiredTicket, error) {
	rows, err := s.db.QueryContext(ctx, `UPDATE passenger_tickets SET status = 'EXPIRED'
		WHERE status = 'ACTIVE' AND (valid_until <= ? OR remaining_journeys = 0)
		RETURNING id, user_id`, formatTime(now))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ExpiredTicket{}
	for rows.Next() {
		var t ExpiredTicket
		if err := rows.Scan(&t.ID, &t.UserID); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// TicketType returns one ticket type by id (ErrNotFound when unknown).
func (s *Store) TicketType(ctx context.Context, id string) (domain.TicketType, error) {
	return getTicketType(ctx, s.db, id)
}
