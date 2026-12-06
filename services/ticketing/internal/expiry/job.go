// Package expiry runs the background job that persists EXPIRED on tickets (FR12).
package expiry

import (
	"context"
	"log/slog"
	"time"
)

// Expirer is the store method the job needs.
type Expirer interface {
	ExpireTickets(ctx context.Context, now time.Time) (int64, error)
}

// Run expires tickets once immediately and then every interval until ctx is cancelled.
// Running it twice is harmless: the update only touches ACTIVE rows (MI-07: never deletes).
func Run(ctx context.Context, st Expirer, interval time.Duration, now func() time.Time, logger *slog.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		RunOnce(ctx, st, now(), logger)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// RunOnce performs one expiry pass and logs the result.
func RunOnce(ctx context.Context, st Expirer, now time.Time, logger *slog.Logger) {
	n, err := st.ExpireTickets(ctx, now)
	if err != nil {
		if ctx.Err() == nil {
			logger.Error("expiry job failed", "error", err)
		}
		return
	}
	if n > 0 {
		logger.Info("tickets expired", "count", n)
	}
}
