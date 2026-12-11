package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/jlduni/projectmetroasd/services/notification/internal/domain"
)

// Targets are the ids of a disruption event that subscriptions can follow (spec 013, decision 1).
type Targets struct {
	LineID         string
	StopIDs        []string
	TripTemplateID string
	TripInstanceID string
}

// FindSubscribers returns, once each and sorted, the users with an active subscription to the
// event's line, any of its stops, its trip template or its trip instance (FR20, AM-12).
func (s *Store) FindSubscribers(ctx context.Context, t Targets) ([]string, error) {
	query := `SELECT DISTINCT user_id FROM subscriptions WHERE is_active = 1 AND (
		(target_type = 'LINE' AND target_id = ?) OR
		(target_type = 'TRIP_TEMPLATE' AND target_id = ?) OR
		(target_type = 'TRIP_INSTANCE' AND target_id = ?)`
	args := []any{t.LineID, t.TripTemplateID, t.TripInstanceID}
	if len(t.StopIDs) > 0 {
		// #nosec G202 -- only "?" placeholders are concatenated; every value is bound (spec 031).
		query += ` OR (target_type = 'STOP' AND target_id IN (?` + strings.Repeat(", ?", len(t.StopIDs)-1) + `))`
		for _, id := range t.StopIDs {
			args = append(args, id)
		}
	}
	query += `) ORDER BY user_id`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []string
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// Delivery retry settings (spec 014, FT-07, FT-08).
const (
	// MaxDeliveryAttempts is the number of failed deliveries after which a notification is given up.
	MaxDeliveryAttempts = 5
	// DeliveryLease is how long a claimed notification is reserved for the worker delivering it.
	// New notifications are created already claimed by the matcher for this long: if the process
	// dies before delivering, the resender picks them up when the lease ends (FT-08).
	DeliveryLease = 60 * time.Second
)

// SaveEventNotifications records the event and stores its notifications in ONE transaction
// (AGENTS.md sections 4.2, 4.4, 4.5):
//   - if event_id is already in processed_events, nothing is stored and alreadyProcessed is true;
//   - a notification whose deduplication_key already exists is skipped.
//
// Stored notifications get next_attempt_at = now + DeliveryLease (FT-08).
//
// It returns only the notifications it actually stored.
func (s *Store) SaveEventNotifications(ctx context.Context, eventID, eventType string, now time.Time, notifications []domain.Notification) (stored []domain.Notification, alreadyProcessed bool, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `INSERT INTO processed_events (event_id, event_type, processed_at) VALUES (?, ?, ?)`,
		eventID, eventType, formatTime(now))
	if isUniqueViolation(err) || isPrimaryKeyViolation(err) {
		return nil, true, nil
	}
	if err != nil {
		return nil, false, err
	}
	for _, n := range notifications {
		res, err := tx.ExecContext(ctx, `INSERT INTO notifications
			(id, user_id, disruption_id, title, message, deduplication_key, channel, status, created_at, next_attempt_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(deduplication_key) DO NOTHING`,
			n.ID, n.UserID, n.DisruptionID, n.Title, n.Message, n.DeduplicationKey, n.Channel, n.Status, n.CreatedAt,
			formatTime(now.Add(DeliveryLease)))
		if err != nil {
			return nil, false, err
		}
		if rows, _ := res.RowsAffected(); rows == 1 {
			stored = append(stored, n)
		}
	}
	return stored, false, tx.Commit()
}

// MarkSent moves the given notifications from PENDING to SENT after delivery (MI-06).
func (s *Store) MarkSent(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	// #nosec G202 -- only "?" placeholders are concatenated; every value is bound (spec 031).
	_, err := s.db.ExecContext(ctx, `UPDATE notifications SET status = 'SENT'
		WHERE status = 'PENDING' AND id IN (?`+strings.Repeat(", ?", len(ids)-1)+`)`, args...)
	return err
}

// ListNotifications returns the user's notifications, newest first, at most limit.
func (s *Store) ListNotifications(ctx context.Context, userID string, limit int) ([]domain.Notification, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, user_id, disruption_id, title, message, deduplication_key, channel, status, created_at
		FROM notifications WHERE user_id = ? ORDER BY created_at DESC, rowid DESC LIMIT ?`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Notification{}
	for rows.Next() {
		var n domain.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.DisruptionID, &n.Title, &n.Message, &n.DeduplicationKey, &n.Channel, &n.Status, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func isPrimaryKeyViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "PRIMARY KEY constraint failed")
}

// ClaimDue reserves up to limit PENDING notifications that are due (next_attempt_at <= now) and not
// given up, by pushing their next_attempt_at to now + lease, and returns them. It is one UPDATE
// statement, so two workers never claim the same notification (FT-08, FT-09).
func (s *Store) ClaimDue(ctx context.Context, now time.Time, lease time.Duration, limit int) ([]domain.Notification, error) {
	rows, err := s.db.QueryContext(ctx, `UPDATE notifications SET next_attempt_at = ?
		WHERE id IN (
			SELECT id FROM notifications
			WHERE status = 'PENDING' AND delivery_attempts < ? AND next_attempt_at <= ?
			ORDER BY next_attempt_at LIMIT ?)
		RETURNING id, user_id, disruption_id, title, message, deduplication_key, channel, status, created_at, delivery_attempts`,
		formatTime(now.Add(lease)), MaxDeliveryAttempts, formatTime(now), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Notification
	for rows.Next() {
		var n domain.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.DisruptionID, &n.Title, &n.Message, &n.DeduplicationKey, &n.Channel, &n.Status, &n.CreatedAt, &n.DeliveryAttempts); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// RecordDeliveryFailure counts a failed delivery of a PENDING notification, keeps the error and
// schedules the next attempt (FT-06). It returns the attempts so far; ErrNotFound if the
// notification is not PENDING any more.
func (s *Store) RecordDeliveryFailure(ctx context.Context, id, reason string, next time.Time) (int, error) {
	var attempts int
	err := s.db.QueryRowContext(ctx, `UPDATE notifications
		SET delivery_attempts = delivery_attempts + 1, last_delivery_error = ?, next_attempt_at = ?
		WHERE id = ? AND status = 'PENDING'
		RETURNING delivery_attempts`, reason, formatTime(next), id).Scan(&attempts)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return attempts, err
}

// DeliveryCounts returns how many notifications are waiting for delivery and how many were given
// up after MaxDeliveryAttempts failures (FT-10).
func (s *Store) DeliveryCounts(ctx context.Context) (pending, givenUp int, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT
			COALESCE(SUM(CASE WHEN delivery_attempts < ? THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN delivery_attempts >= ? THEN 1 ELSE 0 END), 0)
		FROM notifications WHERE status = 'PENDING'`, MaxDeliveryAttempts, MaxDeliveryAttempts).Scan(&pending, &givenUp)
	return pending, givenUp, err
}
