// Package expiry runs the background job that persists EXPIRED on tickets (FR12) and publishes
// TicketExpired for each of them (spec 024).
package expiry

import (
	"context"
	"log/slog"
	"time"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/events"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/store"
)

// Expirer is the store method the job needs.
type Expirer interface {
	ExpireTickets(ctx context.Context, now time.Time) ([]store.ExpiredTicket, error)
}

// Publisher sends one event (implemented by *events.Publisher). Nil disables publishing.
type Publisher interface {
	Publish(ctx context.Context, eventType string, payload any) (events.Envelope, error)
}

// Run expires tickets once immediately and then every interval until ctx is cancelled.
// Running it twice is harmless: the update only touches ACTIVE rows (MI-07: never deletes).
func Run(ctx context.Context, st Expirer, interval time.Duration, now func() time.Time, logger *slog.Logger, pub Publisher) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		RunOnce(ctx, st, now(), logger, pub)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// RunOnce performs one expiry pass, logs the result and publishes one TicketExpired per ticket it
// expired. A publishing failure is logged and the pass continues (best effort, no outbox: spec 024
// TE-03, NFR1); the ticket stays EXPIRED and is not published again.
func RunOnce(ctx context.Context, st Expirer, now time.Time, logger *slog.Logger, pub Publisher) {
	expired, err := st.ExpireTickets(ctx, now)
	if err != nil {
		if ctx.Err() == nil {
			logger.Error("expiry job failed", "error", err)
		}
		return
	}
	if len(expired) > 0 {
		logger.Info("tickets expired", "count", len(expired))
	}
	if pub == nil {
		return
	}
	at := now.UTC().Truncate(time.Second)
	for _, t := range expired {
		payload := events.TicketExpiredPayload{TicketID: t.ID, UserID: t.UserID, ExpiredAt: at}
		if _, err := pub.Publish(ctx, events.TicketExpired, payload); err != nil {
			logger.Warn("event not published", "event_type", events.TicketExpired, "ticket_id", t.ID, "error", err)
		}
	}
}
