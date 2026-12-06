package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite" // pure-Go SQLite driver, works with CGO_ENABLED=0
)

// Errors returned to the API layer.
var (
	ErrNotFound = errors.New("not found")
	// ErrConflict: an Idempotency-Key reused with a different payload or user (NFR3).
	ErrConflict = errors.New("idempotency key reused with a different request")
)

// timeLayout is the UTC ISO-8601 format stored in TEXT columns (AGENTS.md section 5.3). It has a
// fixed width, so string comparison in SQL matches time order.
const timeLayout = "2006-01-02T15:04:05Z"

func formatTime(t time.Time) string { return t.UTC().Format(timeLayout) }

func parseTime(s string) (time.Time, error) { return time.Parse(timeLayout, s) }

// Store is the Ticketing database. It owns ticket_types, passenger_tickets and the idempotency
// tables, validations and trip_occupancy; no other service opens this file (AGENTS.md section 3.1).
type Store struct {
	db  *sql.DB
	occ OccupancyConfig
}

// Open opens (or creates) the SQLite file at path and applies the migrations.
func Open(ctx context.Context, path string) (*Store, error) {
	// WAL + busy_timeout for concurrent readers; foreign keys inside this database (section 5.9);
	// _txlock=immediate makes every transaction BEGIN IMMEDIATE, so writers are serialised.
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_txlock=immediate", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db, occ: DefaultOccupancyConfig}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// Ping reports whether the database answers (used by GET /health).
func (s *Store) Ping(ctx context.Context) error {
	var one int
	return s.db.QueryRowContext(ctx, "SELECT 1").Scan(&one)
}

func isUniqueViolation(err error) bool {
	return err != nil && (strings.Contains(err.Error(), "UNIQUE constraint failed") ||
		strings.Contains(err.Error(), "PRIMARY KEY constraint failed"))
}

func nullableInt(v *int) any {
	if v == nil {
		return nil
	}
	return *v
}

func intPtr(n sql.NullInt64) *int {
	if !n.Valid {
		return nil
	}
	v := int(n.Int64)
	return &v
}

func strPtr(n sql.NullString) *string {
	if !n.Valid {
		return nil
	}
	v := n.String
	return &v
}
