package store

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/jlduni/projectmetroasd/services/notification/internal/domain"
)

const subscriptionColumns = "id, user_id, target_type, target_id, created_at"

func scanSubscription(row interface{ Scan(...any) error }) (domain.Subscription, error) {
	var s domain.Subscription
	err := row.Scan(&s.ID, &s.UserID, &s.TargetType, &s.TargetID, &s.CreatedAt)
	return s, err
}

// CreateSubscription stores a new active subscription, or returns the user's existing active one
// for the same target with created=false (spec 012, decision 3). The partial UNIQUE index makes
// this safe under concurrent identical requests: only one row can ever be inserted. targetType and
// targetID must already be normalised (domain.NormalizeTarget).
func (s *Store) CreateSubscription(ctx context.Context, userID, targetType, targetID string, now time.Time) (domain.Subscription, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Subscription{}, false, err
	}
	defer tx.Rollback()

	sub := domain.Subscription{ID: uuid.NewString(), UserID: userID, TargetType: targetType, TargetID: targetID, CreatedAt: formatTime(now)}
	_, err = tx.ExecContext(ctx, `INSERT INTO subscriptions (id, user_id, target_type, target_id, created_at)
		VALUES (?, ?, ?, ?, ?)`, sub.ID, sub.UserID, sub.TargetType, sub.TargetID, sub.CreatedAt)
	if isUniqueViolation(err) {
		existing, err := scanSubscription(tx.QueryRowContext(ctx, `SELECT `+subscriptionColumns+` FROM subscriptions
			WHERE user_id = ? AND target_type = ? AND target_id = ? AND is_active = 1`, userID, targetType, targetID))
		if err != nil {
			return domain.Subscription{}, false, err
		}
		return existing, false, tx.Commit()
	}
	if err != nil {
		return domain.Subscription{}, false, err
	}
	return sub, true, tx.Commit()
}

// ListSubscriptions returns the user's active subscriptions, newest first.
func (s *Store) ListSubscriptions(ctx context.Context, userID string) ([]domain.Subscription, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+subscriptionColumns+` FROM subscriptions
		WHERE user_id = ? AND is_active = 1 ORDER BY created_at DESC, rowid DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	subs := []domain.Subscription{}
	for rows.Next() {
		sub, err := scanSubscription(rows)
		if err != nil {
			return nil, err
		}
		subs = append(subs, sub)
	}
	return subs, rows.Err()
}

// UpdateSubscription changes the target of one of the user's active subscriptions. ErrNotFound if
// it is not theirs or was removed; ErrDuplicate if they already follow the new target.
func (s *Store) UpdateSubscription(ctx context.Context, userID, id, targetType, targetID string) (domain.Subscription, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Subscription{}, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `UPDATE subscriptions SET target_type = ?, target_id = ?
		WHERE id = ? AND user_id = ? AND is_active = 1`, targetType, targetID, id, userID)
	if isUniqueViolation(err) {
		return domain.Subscription{}, ErrDuplicate
	}
	if err != nil {
		return domain.Subscription{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.Subscription{}, ErrNotFound
	}
	sub, err := scanSubscription(tx.QueryRowContext(ctx, `SELECT `+subscriptionColumns+` FROM subscriptions WHERE id = ?`, id))
	if err != nil {
		return domain.Subscription{}, err
	}
	return sub, tx.Commit()
}

// RemoveSubscription marks one of the user's active subscriptions as removed; the row is kept
// (MI-07). ErrNotFound if it is not theirs or was already removed.
func (s *Store) RemoveSubscription(ctx context.Context, userID, id string, now time.Time) error {
	res, err := s.db.ExecContext(ctx, `UPDATE subscriptions SET is_active = 0, removed_at = ?
		WHERE id = ? AND user_id = ? AND is_active = 1`, formatTime(now), id, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
