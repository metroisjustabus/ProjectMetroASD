// Package matcher turns events into notifications (spec 013): it finds the passengers affected by a
// disruption through their subscriptions (FR20), applies their preferences (FR19), stores at most
// one notification per user + disruption + type (AM-12) and ignores repeated events (AM-15).
// FR9 (ticket holders) waits for the team's IN-01 decision.
package matcher

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/jlduni/projectmetroasd/services/notification/internal/consumer"
	"github.com/jlduni/projectmetroasd/services/notification/internal/domain"
	"github.com/jlduni/projectmetroasd/services/notification/internal/store"
)

// Matcher implements consumer.Handler.
type Matcher struct {
	store  *store.Store
	logger *slog.Logger
	now    func() time.Time
}

// New creates a Matcher. now may be nil (time.Now).
func New(st *store.Store, logger *slog.Logger, now func() time.Time) *Matcher {
	if now == nil {
		now = time.Now
	}
	return &Matcher{store: st, logger: logger, now: now}
}

var _ consumer.Handler = (*Matcher)(nil)

// Handle processes one event. Returning an error sends it to the DLQ (spec 011); nothing is
// half-stored, because all writes for an event happen in one transaction.
func (m *Matcher) Handle(ctx context.Context, env consumer.Envelope) error {
	log := m.logger.With("event_id", env.EventID, "event_type", env.EventType)
	if !domain.IsDisruptionEvent(env.EventType) {
		// TicketPurchased / TicketExpired: recorded only, until IN-01 decides how FR9 matches
		// ticket holders (spec 013, decision 3).
		_, already, err := m.store.SaveEventNotifications(ctx, env.EventID, env.EventType, m.now(), nil)
		if err != nil {
			return fmt.Errorf("record %s: %w", env.EventType, err)
		}
		log.Info("ticket event recorded, no notification (FR9 waits for IN-01)", "duplicate", already)
		return nil
	}

	ev, err := domain.ParseDisruptionEvent(env.EventType, env.Payload)
	if err != nil {
		return err
	}
	p := ev.Payload
	users, err := m.store.FindSubscribers(ctx, store.Targets{
		LineID: p.LineID, StopIDs: p.StopIDs, TripTemplateID: p.TripTemplateID, TripInstanceID: p.TripInstanceID,
	})
	if err != nil {
		return fmt.Errorf("find subscribers: %w", err)
	}

	now := m.now()
	title, message := ev.Text()
	var notifications []domain.Notification
	skipped := 0
	for _, user := range users {
		prefs, err := m.store.GetPreferences(ctx, user)
		if err != nil {
			return fmt.Errorf("preferences of %s: %w", user, err)
		}
		if !prefs.Wants(ev.PreferenceType) { // FR19
			skipped++
			continue
		}
		notifications = append(notifications, domain.Notification{
			ID:               uuid.NewString(),
			UserID:           user,
			DisruptionID:     p.DisruptionID,
			Title:            title,
			Message:          message,
			DeduplicationKey: domain.DeduplicationKey(user, p.DisruptionID, ev.NotificationType),
			Channel:          prefs.Channel,
			Status:           domain.StatusPending,
			CreatedAt:        now.UTC().Format("2006-01-02T15:04:05Z"),
		})
	}

	stored, already, err := m.store.SaveEventNotifications(ctx, env.EventID, env.EventType, now, notifications)
	if err != nil {
		return fmt.Errorf("save notifications: %w", err)
	}
	if already {
		log.Info("duplicate event ignored")
		return nil
	}

	m.deliver(ctx, log, stored)
	log.Info("event processed", "disruption_id", p.DisruptionID, "subscribers", len(users),
		"skipped_by_preferences", skipped, "notified", len(stored),
		"already_notified", len(notifications)-len(stored))
	return nil
}

// deliver simulates delivery (MI-06): in-app notifications are already visible once stored; email
// is a structured log line. Then they are marked SENT. A failure here leaves them PENDING; nothing
// is lost (#32 adds resending).
func (m *Matcher) deliver(ctx context.Context, log *slog.Logger, notifications []domain.Notification) {
	ids := make([]string, 0, len(notifications))
	for _, n := range notifications {
		if n.Channel == domain.ChannelEmail {
			log.Info("email sent (simulated)", "notification_id", n.ID, "user_id", n.UserID, "title", n.Title)
		}
		ids = append(ids, n.ID)
	}
	if err := m.store.MarkSent(ctx, ids); err != nil {
		log.Error("could not mark notifications as sent; they stay PENDING", "error", err.Error())
	}
}
