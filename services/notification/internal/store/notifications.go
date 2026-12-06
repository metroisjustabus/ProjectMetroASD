package store

import (
	"context"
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

// SaveEventNotifications records the event and stores its notifications in ONE transaction
// (AGENTS.md sections 4.2, 4.4, 4.5):
//   - if event_id is already in processed_events, nothing is stored and alreadyProcessed is true;
//   - a notification whose deduplication_key already exists is skipped.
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
			(id, user_id, disruption_id, title, message, deduplication_key, channel, status, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(deduplication_key) DO NOTHING`,
			n.ID, n.UserID, n.DisruptionID, n.Title, n.Message, n.DeduplicationKey, n.Channel, n.Status, n.CreatedAt)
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
