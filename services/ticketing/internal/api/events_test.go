package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/events"
)

type recordingPublisher struct {
	mu   sync.Mutex
	sent []events.TicketPurchasedPayload
	err  error
}

func (p *recordingPublisher) Publish(_ context.Context, eventType string, payload any) (events.Envelope, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if eventType != events.TicketPurchased {
		return events.Envelope{}, errors.New("unexpected event " + eventType)
	}
	p.sent = append(p.sent, payload.(events.TicketPurchasedPayload))
	return events.Envelope{}, p.err
}

// newEventsEnv is newEnv with a publisher; done receives one value per publish attempt.
func newEventsEnv(t *testing.T, pub *recordingPublisher) (*testEnv, chan struct{}) {
	t.Helper()
	env := newEnv(t)
	done := make(chan struct{}, 10)
	env.router = NewRouter(env.store, Config{
		JWTSecret: testSecret,
		Logger:    slog.New(slog.NewJSONHandler(io.Discard, nil)),
		Now:       func() time.Time { return env.now },
		Events:    pub,
		Published: func() { done <- struct{}{} },
	})
	return env, done
}

func waitPublish(t *testing.T, done chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("no publish attempt")
	}
}

// Spec 024 (TE-01, NFR3): a new purchase publishes TicketPurchased once; a replay publishes nothing.
func TestPurchasePublishesTicketPurchasedOnce(t *testing.T) {
	pub := &recordingPublisher{}
	e, done := newEventsEnv(t, pub)
	tok := passenger(t, "user-a")
	first := e.do("POST", "/api/tickets", tok, "key-1", buyBody("T2"))
	if first.Code != 201 {
		t.Fatalf("first: %d %s", first.Code, first.Body)
	}
	waitPublish(t, done)
	if w := e.do("POST", "/api/tickets", tok, "key-1", buyBody("T2")); w.Code != 200 {
		t.Fatalf("replay: %d", w.Code)
	}
	select {
	case <-done:
		t.Fatal("the replay published again")
	case <-time.After(100 * time.Millisecond):
	}

	var tk struct{ ID string }
	json.Unmarshal(first.Body.Bytes(), &tk)
	pub.mu.Lock()
	defer pub.mu.Unlock()
	ten := 10
	want := events.TicketPurchasedPayload{
		TicketID: tk.ID, UserID: "user-a", TicketTypeID: pub.sent[0].TicketTypeID,
		PurchaseTimestamp: testNow, ValidUntil: time.Date(2027, 1, 2, 8, 0, 0, 0, time.UTC), RemainingJourneys: &ten,
	}
	got := pub.sent[0]
	if len(pub.sent) != 1 || got.TicketID != want.TicketID || got.UserID != want.UserID ||
		!got.PurchaseTimestamp.Equal(want.PurchaseTimestamp) || !got.ValidUntil.Equal(want.ValidUntil) ||
		got.RemainingJourneys == nil || *got.RemainingJourneys != 10 || got.LineRestrictionID != nil ||
		got.PurchaseTimestamp.Location() != time.UTC {
		t.Fatalf("sent %+v", pub.sent)
	}
}

// Spec 024 (TE-03, NFR1): a broker failure does not change the purchase answer.
func TestPurchaseSucceedsWhenPublishFails(t *testing.T) {
	pub := &recordingPublisher{err: errors.New("broker down")}
	e, done := newEventsEnv(t, pub)
	if w := e.do("POST", "/api/tickets", passenger(t, "user-a"), "key-1", buyBody("T1")); w.Code != 201 {
		t.Fatalf("purchase: %d %s", w.Code, w.Body)
	}
	waitPublish(t, done)
}
