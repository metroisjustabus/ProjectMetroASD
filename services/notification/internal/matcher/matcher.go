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
	"github.com/jlduni/projectmetroasd/services/notification/internal/delivery"
	"github.com/jlduni/projectmetroasd/services/notification/internal/domain"
	"github.com/jlduni/projectmetroasd/services/notification/internal/store"
)

// Matcher implements consumer.Handler.
type Matcher struct {
	store      *store.Store
	dispatcher *delivery.Dispatcher
	logger     *slog.Logger
	now        func() time.Time
}

// New creates a Matcher that hands new notifications to the dispatcher (spec 014). now may be nil
// (time.Now).
func New(st *store.Store, dispatcher *delivery.Dispatcher, logger *slog.Logger, now func() time.Time) *Matcher {
	if now == nil {
		now = time.Now
	}
	return &Matcher{store: st, dispatcher: dispatcher, logger: logger, now: now}
}

var _ consumer.Handler = (*Matcher)(nil)

// Handle processes one event. A payload that breaks the contract is a permanent error (→ DLQ at
// once); any other error is retried by the consumer (spec 014, FT-01, FT-02). Nothing is
// half-stored, because all writes for an event happen in one transaction, so a retry is safe
// (FT-04).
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
		return consumer.Permanent(err)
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

	// Delivery failures do not fail the event: the notifications are stored and the resender
	// retries them (FT-06).
	m.dispatcher.Deliver(ctx, stored)
	log.Info("event processed", "disruption_id", p.DisruptionID, "subscribers", len(users),
		"skipped_by_preferences", skipped, "notified", len(stored),
		"already_notified", len(notifications)-len(stored))
	return nil
}
