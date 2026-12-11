package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path/filepath"

	"github.com/jlduni/projectmetroasd/services/core/migrations"
	_ "modernc.org/sqlite"
)

// ErrNotFound indicates that an identifier has no corresponding resource.
var ErrNotFound = errors.New("resource not found")

// Store owns the Core SQLite connection pool.
type Store struct {
	db            *sql.DB
	timetableDemo bool
}

// Open initializes the Core database and applies its pending migrations.
func Open(ctx context.Context, path string) (*Store, error) {
	return open(ctx, path, false)
}

func open(ctx context.Context, path string, timetableDemo bool) (*Store, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	dsn := url.URL{Scheme: "file", Path: filepath.ToSlash(absolutePath)}
	dsn.RawQuery = url.Values{"_pragma": {"busy_timeout(5000)", "foreign_keys(1)", "journal_mode(WAL)"}, "_txlock": {"immediate"}}.Encode()
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	s := &Store{db: db, timetableDemo: timetableDemo}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
        version TEXT NOT NULL PRIMARY KEY,
        applied_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
    )`); err != nil {
		return err
	}
	paths, err := fs.Glob(migrations.Files, "*.sql")
	if err != nil {
		return err
	}
	for _, path := range paths {
		if err := s.applyMigration(ctx, path); err != nil {
			return fmt.Errorf("apply migration %s: %w", path, err)
		}
	}
	return nil
}

func (s *Store) applyMigration(ctx context.Context, path string) (result error) {
	// MI-07: the single approved table rebuild must preserve every referenced ID.
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	rebuild := path == "0005_network_management.sql"
	if rebuild {
		if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys=OFF"); err != nil {
			return err
		}
		defer func() {
			// Restore even if the migration context was cancelled.
			if _, err := conn.ExecContext(context.Background(), "PRAGMA foreign_keys=ON"); err != nil {
				result = errors.Join(result, err)
				return
			}
			var enabled int
			if err := conn.QueryRowContext(context.Background(), "PRAGMA foreign_keys").Scan(&enabled); err != nil || enabled != 1 {
				result = errors.Join(result, fmt.Errorf("failed to restore foreign keys: %v", err))
			}
		}()
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var applied bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (
        SELECT 1 FROM schema_migrations WHERE version = ?
    )`, path).Scan(&applied); err != nil {
		return err
	}
	if applied {
		return nil
	}
	sqlText, err := migrations.Files.ReadFile(path)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, string(sqlText)); err != nil {
		return err
	}
	if rebuild {
		rows, err := tx.QueryContext(ctx, "PRAGMA foreign_key_check")
		if err != nil {
			return err
		}
		violation := rows.Next()
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		if violation {
			return errors.New("network migration would violate a foreign key")
		}
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations (version) VALUES (?)", path); err != nil {
		return err
	}
	return tx.Commit()
}
