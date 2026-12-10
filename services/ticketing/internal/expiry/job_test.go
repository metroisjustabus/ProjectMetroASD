package expiry

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/events"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/store"
)

type fakeStore struct {
	calls   atomic.Int32
	expired []store.ExpiredTicket
}

func (f *fakeStore) ExpireTickets(context.Context, time.Time) ([]store.ExpiredTicket, error) {
	f.calls.Add(1)
	return f.expired, nil
}

type fakePublisher struct {
	mu       sync.Mutex
	sent     []events.TicketExpiredPayload
	failNext bool
}

func (p *fakePublisher) Publish(_ context.Context, eventType string, payload any) (events.Envelope, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if eventType != events.TicketExpired {
		return events.Envelope{}, errors.New("unexpected event " + eventType)
	}
	if p.failNext {
		p.failNext = false
		return events.Envelope{}, errors.New("broker down")
	}
	p.sent = append(p.sent, payload.(events.TicketExpiredPayload))
	return events.Envelope{}, nil
}

func TestRunRunsImmediatelyAndOnTicks(t *testing.T) {
	f := &fakeStore{}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		Run(ctx, f, 10*time.Millisecond, time.Now, slog.New(slog.NewJSONHandler(io.Discard, nil)), nil)
		close(done)
	}()
	deadline := time.Now().Add(2 * time.Second)
	for f.calls.Load() < 3 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	<-done
	if f.calls.Load() < 3 {
		t.Fatalf("job ran %d times", f.calls.Load())
	}
}

// Spec 024 (TE-02, TE-03): one TicketExpired per expired ticket, in UTC; a failed publish is logged
// and the other tickets are still published.
func TestRunOncePublishesOneEventPerExpiredTicket(t *testing.T) {
	st := &fakeStore{expired: []store.ExpiredTicket{{ID: "t-1", UserID: "u-1"}, {ID: "t-2", UserID: "u-2"}}}
	pub := &fakePublisher{failNext: true}
	var logs bytes.Buffer
	now := time.Date(2026, 12, 9, 22, 30, 15, 500, time.FixedZone("x", 3600))
	RunOnce(context.Background(), st, now, slog.New(slog.NewJSONHandler(&logs, nil)), pub)

	if len(pub.sent) != 1 || pub.sent[0] != (events.TicketExpiredPayload{
		TicketID: "t-2", UserID: "u-2", ExpiredAt: time.Date(2026, 12, 9, 21, 30, 15, 0, time.UTC),
	}) {
		t.Fatalf("sent %+v", pub.sent)
	}
	if !strings.Contains(logs.String(), `"ticket_id":"t-1"`) || !strings.Contains(logs.String(), "event not published") {
		t.Fatalf("failure not logged: %s", logs.String())
	}
}

func TestRunOnceWithoutPublisherOrTickets(t *testing.T) {
	pub := &fakePublisher{}
	RunOnce(context.Background(), &fakeStore{}, time.Now(), slog.New(slog.NewJSONHandler(io.Discard, nil)), pub)
	RunOnce(context.Background(), &fakeStore{expired: []store.ExpiredTicket{{ID: "t", UserID: "u"}}}, time.Now(),
		slog.New(slog.NewJSONHandler(io.Discard, nil)), nil)
	if len(pub.sent) != 0 {
		t.Fatalf("published %v", pub.sent)
	}
}
