package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

const (
	RolePassenger = "PASSENGER"
	RoleStaff     = "STAFF"
)

type User struct {
	ID           string `json:"-"`
	Email        string `json:"-"`
	PasswordHash string `json:"-"`
	Role         string `json:"-"`
}

type AuthSession struct {
	IDHash     string
	UserID     string
	Role       string
	CSRFToken  string
	CreatedAt  time.Time
	LastSeenAt time.Time
	ExpiresAt  time.Time
}

func authTimestamp(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

// CreateUser preserves the original account when an email is already registered.
func (s *Store) CreateUser(ctx context.Context, user User, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO users (id, email, password_hash, role, created_at)
		VALUES (?, ?, ?, ?, ?) ON CONFLICT (email) DO NOTHING`,
		user.ID, user.Email, user.PasswordHash, user.Role, authTimestamp(now))
	return err
}

func (s *Store) UserByEmail(ctx context.Context, email string) (User, error) {
	var user User
	err := s.db.QueryRowContext(ctx, `SELECT id, email, password_hash, role FROM users WHERE email = ?`, email).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return user, err
}

func (s *Store) AuthSession(ctx context.Context, idHash string) (AuthSession, error) {
	var session AuthSession
	var created, seen, expiry string
	err := s.db.QueryRowContext(ctx, `SELECT a.id_hash, COALESCE(u.id, ''), COALESCE(u.role, ''),
		a.csrf_token, a.created_at, a.last_seen_at, a.expires_at
		FROM auth_sessions a LEFT JOIN users u ON a.user_id = u.id WHERE a.id_hash = ?`, idHash).
		Scan(&session.IDHash, &session.UserID, &session.Role, &session.CSRFToken, &created, &seen, &expiry)
	if errors.Is(err, sql.ErrNoRows) {
		return session, ErrNotFound
	}
	if err != nil {
		return session, err
	}
	if session.CreatedAt, err = time.Parse(time.RFC3339, created); err != nil {
		return session, err
	}
	if session.LastSeenAt, err = time.Parse(time.RFC3339, seen); err != nil {
		return session, err
	}
	session.ExpiresAt, err = time.Parse(time.RFC3339, expiry)
	return session, err
}

type sessionWriter interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func insertAuthSession(ctx context.Context, db sessionWriter, session AuthSession) error {
	var userID any
	if session.UserID != "" {
		userID = session.UserID
	}
	_, err := db.ExecContext(ctx, `INSERT INTO auth_sessions
		(id_hash, user_id, csrf_token, created_at, last_seen_at, expires_at) VALUES (?, ?, ?, ?, ?, ?)`,
		session.IDHash, userID, session.CSRFToken, authTimestamp(session.CreatedAt),
		authTimestamp(session.LastSeenAt), authTimestamp(session.ExpiresAt))
	return err
}

func (s *Store) CreatePreSession(ctx context.Context, session AuthSession) error {
	return insertAuthSession(ctx, s.db, session)
}

// AuthenticateSession consumes the pre-session and creates a new session atomically.
func (s *Store) AuthenticateSession(ctx context.Context, previousIDHash string, session AuthSession) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `DELETE FROM auth_sessions
		WHERE id_hash = ? AND user_id IS NULL AND expires_at > ?`, previousIDHash, authTimestamp(session.CreatedAt))
	if err := requireSessionRow(result, err); err != nil {
		return err
	}
	if err := insertAuthSession(ctx, tx, session); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) TouchSession(ctx context.Context, idHash string, now time.Time, idle time.Duration) error {
	timestamp := authTimestamp(now)
	return requireSessionRow(s.db.ExecContext(ctx, `UPDATE auth_sessions SET last_seen_at = MAX(last_seen_at, ?)
		WHERE id_hash = ? AND user_id IS NOT NULL AND expires_at > ? AND last_seen_at > ?`,
		timestamp, idHash, timestamp, authTimestamp(now.Add(-idle))))
}

func (s *Store) DeleteSession(ctx context.Context, idHash string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM auth_sessions WHERE id_hash = ?", idHash)
	return err
}

func (s *Store) DeleteExpiredSessions(ctx context.Context, now time.Time, idle time.Duration) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM auth_sessions
		WHERE expires_at <= ? OR (user_id IS NOT NULL AND last_seen_at <= ?)`,
		authTimestamp(now), authTimestamp(now.Add(-idle)))
	return err
}

func requireSessionRow(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return ErrNotFound
	}
	return err
}
