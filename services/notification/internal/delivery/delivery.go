// Package delivery sends stored notifications through their channel and retries failed
// deliveries (spec 014, NFR2, MI-06). In-app delivery cannot fail: a stored notification is
// already visible in GET /api/notifications, which is also the fallback when email fails.
package delivery

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"math/rand/v2"
	"strconv"
	"time"

	"github.com/jlduni/projectmetroasd/services/notification/internal/domain"
	"github.com/jlduni/projectmetroasd/services/notification/internal/store"
)

// Sender delivers one notification through one channel.
type Sender interface {
	Send(ctx context.Context, n domain.Notification) error
}

// InApp needs no action: storing the notification made it visible to the passenger.
type InApp struct{}

// Send always succeeds.
func (InApp) Send(context.Context, domain.Notification) error { return nil }

// ErrSimulatedFailure is returned by Email when EMAIL_FAILURE_RATE makes it fail.
var ErrSimulatedFailure = errors.New("simulated email failure")

// Email simulates an email gateway with a log line (MI-06). With FailureRate > 0 it fails that
// fraction of the time, to demonstrate retries (spec 014, decision 4).
type Email struct {
	FailureRate float64
	Rand        func() float64 // defaults to math/rand/v2 Float64
	Logger      *slog.Logger
}

// Send logs the simulated email or fails with ErrSimulatedFailure.
func (e Email) Send(_ context.Context, n domain.Notification) error {
	r := rand.Float64
	if e.Rand != nil {
		r = e.Rand
	}
	if e.FailureRate > 0 && r() < e.FailureRate {
		return ErrSimulatedFailure
	}
	e.Logger.Info("email sent (simulated)", "notification_id", n.ID, "user_id", n.UserID, "title", n.Title)
	return nil
}

// ParseFailureRate reads EMAIL_FAILURE_RATE: empty means 0; otherwise a number from 0 to 1.
func ParseFailureRate(v string) (float64, error) {
	if v == "" {
		return 0, nil
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || math.IsNaN(f) || f < 0 || f > 1 {
		return 0, fmt.Errorf("EMAIL_FAILURE_RATE must be a number from 0 to 1, got %q", v)
	}
	return f, nil
}

// RetryBackoff is the wait before retrying a notification that has failed `failures` times:
// 30 s, 1 min, 2 min, ... at most 10 min (FT-07).
func RetryBackoff(failures int) time.Duration {
	const base, max = 30 * time.Second, 10 * time.Minute
	if failures < 1 {
		return base
	}
	if failures > 10 {
		return max
	}
	d := base << (failures - 1)
	if d > max {
		return max
	}
	return d
}

// Dispatcher delivers notifications and records the outcome.
type Dispatcher struct {
	store   *store.Store
	senders map[string]Sender
	logger  *slog.Logger
	now     func() time.Time
}

// NewDispatcher creates a dispatcher with one sender per channel. now may be nil (time.Now).
func NewDispatcher(st *store.Store, senders map[string]Sender, logger *slog.Logger, now func() time.Time) *Dispatcher {
	if now == nil {
		now = time.Now
	}
	return &Dispatcher{store: st, senders: senders, logger: logger, now: now}
}

// Deliver sends each notification. Success → SENT. Failure → the notification stays PENDING
// (visible in-app), the failure is recorded and the next attempt scheduled; after
// store.MaxDeliveryAttempts failures it is given up and logged at ERROR (FT-06, FT-07).
// Deliver never returns an error: whatever fails is left for the resender.
func (d *Dispatcher) Deliver(ctx context.Context, list []domain.Notification) {
	for _, n := range list {
		log := d.logger.With("notification_id", n.ID, "user_id", n.UserID, "channel", n.Channel)
		err := d.send(ctx, n)
		if err == nil {
			if err := d.store.MarkSent(ctx, []string{n.ID}); err != nil {
				// Stays PENDING; redelivered after the lease (at-least-once).
				log.Error("could not mark notification as sent", "error", err.Error())
			}
			continue
		}
		next := d.now().Add(RetryBackoff(n.DeliveryAttempts + 1))
		attempts, rerr := d.store.RecordDeliveryFailure(ctx, n.ID, err.Error(), next)
		switch {
		case rerr != nil:
			log.Error("delivery failed and could not be recorded", "reason", err.Error(), "error", rerr.Error())
		case attempts >= store.MaxDeliveryAttempts:
			log.Error("delivery given up", "reason", err.Error(), "attempts", attempts)
		default:
			log.Warn("delivery failed, will retry", "reason", err.Error(), "attempts", attempts,
				"retry_at", next.UTC().Format(time.RFC3339))
		}
	}
}

func (d *Dispatcher) send(ctx context.Context, n domain.Notification) error {
	s, ok := d.senders[n.Channel]
	if !ok {
		return fmt.Errorf("no sender for channel %s", n.Channel)
	}
	return s.Send(ctx, n)
}

// Resender periodically delivers PENDING notifications that are due: failed deliveries whose
// backoff ended and notifications left behind by a crash (FT-07, FT-08).
type Resender struct {
	Store      *store.Store
	Dispatcher *Dispatcher
	Logger     *slog.Logger
	Now        func() time.Time
	Interval   time.Duration // default 30 s
	Lease      time.Duration // default store.DeliveryLease
	Batch      int           // default 100
}

// RunOnce claims and delivers due notifications until none are left; it returns how many.
func (r *Resender) RunOnce(ctx context.Context) (int, error) {
	now, lease, batch := time.Now, r.Lease, r.Batch
	if r.Now != nil {
		now = r.Now
	}
	if lease <= 0 {
		lease = store.DeliveryLease
	}
	if batch <= 0 {
		batch = 100
	}
	total := 0
	for ctx.Err() == nil {
		due, err := r.Store.ClaimDue(ctx, now(), lease, batch)
		if err != nil {
			return total, err
		}
		r.Dispatcher.Deliver(ctx, due)
		total += len(due)
		if len(due) < batch {
			break
		}
	}
	return total, nil
}

// Run calls RunOnce at start and then every Interval until ctx is done. Errors are logged and the
// loop goes on, so a database problem never stops it or the service (FT-12).
func (r *Resender) Run(ctx context.Context) {
	interval := r.Interval
	if interval <= 0 {
		interval = 30 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		n, err := r.RunOnce(ctx)
		if err != nil && ctx.Err() == nil {
			r.Logger.Error("resending notifications failed, will try again", "error", err.Error(), "retry_in", interval.String())
		} else if n > 0 {
			r.Logger.Info("due notifications processed", "count", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
