package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	"github.com/jlduni/projectmetroasd/services/notification/internal/domain"
)

// GetPreferences returns the user's saved preferences, or the defaults (IsDefault true) if they
// never saved any. Defaults are not written to the database.
func (s *Store) GetPreferences(ctx context.Context, userID string) (domain.Preferences, error) {
	var p domain.Preferences
	var delays, cancellations, diversions int
	err := s.db.QueryRowContext(ctx, `SELECT notify_delays, notify_cancellations, notify_diversions, channel
		FROM notification_preferences WHERE user_id = ?`, userID).Scan(&delays, &cancellations, &diversions, &p.Channel)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.DefaultPreferences(), nil
	}
	if err != nil {
		return p, err
	}
	p.NotifyDelays, p.NotifyCancellations, p.NotifyDiversions = delays == 1, cancellations == 1, diversions == 1
	return p, nil
}

// SavePreferences creates or replaces the user's single preferences row (UNIQUE user_id).
func (s *Store) SavePreferences(ctx context.Context, userID string, p domain.Preferences) (domain.Preferences, error) {
	if err := p.Validate(); err != nil {
		return p, err
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO notification_preferences
		(id, user_id, notify_delays, notify_cancellations, notify_diversions, channel)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(user_id) DO UPDATE SET
			notify_delays = excluded.notify_delays,
			notify_cancellations = excluded.notify_cancellations,
			notify_diversions = excluded.notify_diversions,
			channel = excluded.channel`,
		uuid.NewString(), userID, boolToInt(p.NotifyDelays), boolToInt(p.NotifyCancellations), boolToInt(p.NotifyDiversions), p.Channel)
	if err != nil {
		return p, err
	}
	p.IsDefault = false
	return p, nil
}
