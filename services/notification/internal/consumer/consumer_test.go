package consumer

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"
)

// EV-05: reconnect waits double from 1s and stop at the maximum.
func TestBackoff(t *testing.T) {
	max := 30 * time.Second
	want := []time.Duration{1, 2, 4, 8, 16, 30, 30}
	for attempt, w := range want {
		if got := Backoff(attempt, max); got != w*time.Second {
			t.Errorf("Backoff(%d) = %v, want %v", attempt, got, w*time.Second)
		}
	}
	if got := Backoff(1000, max); got != max {
		t.Errorf("Backoff(1000) = %v, want %v", got, max)
	}
}

type fakeDelivery struct{ acked, nacked, requeued bool }

func (f *fakeDelivery) Ack(bool) error { f.acked = true; return nil }
func (f *fakeDelivery) Nack(_, requeue bool) error {
	f.nacked, f.requeued = true, requeue
	return nil
}

func newTestConsumer(h Handler) *Consumer {
	return New(DefaultConfig(""), h, slog.New(slog.NewJSONHandler(io.Discard, nil)))
}

// EV-04: a valid event reaches the handler and is acked.
func TestHandleValidEventIsAcked(t *testing.T) {
	var got Envelope
	c := newTestConsumer(HandlerFunc(func(_ context.Context, env Envelope) error { got = env; return nil }))
	d := &fakeDelivery{}
	c.handle(context.Background(), []byte(validEnvelope), "m1", d)
	if !d.acked || d.nacked {
		t.Fatalf("expected ack only, got %+v", d)
	}
	if got.EventType != "TripDelayed" {
		t.Errorf("handler got %+v", got)
	}
}

// EV-04: an invalid event never reaches the handler and is nacked without requeue (→ DLQ).
func TestHandleInvalidEventGoesToDLQ(t *testing.T) {
	called := false
	c := newTestConsumer(HandlerFunc(func(context.Context, Envelope) error { called = true; return nil }))
	d := &fakeDelivery{}
	c.handle(context.Background(), []byte(`{"broken":`), "m2", d)
	if called {
		t.Error("handler must not be called for an invalid envelope")
	}
	if d.acked || !d.nacked || d.requeued {
		t.Fatalf("expected nack without requeue, got %+v", d)
	}
}

// EV-04: a handler error is nacked without requeue (→ DLQ); #32 adds retries before that.
func TestHandleHandlerErrorGoesToDLQ(t *testing.T) {
	c := newTestConsumer(HandlerFunc(func(context.Context, Envelope) error { return errors.New("boom") }))
	d := &fakeDelivery{}
	c.handle(context.Background(), []byte(validEnvelope), "m3", d)
	if d.acked || !d.nacked || d.requeued {
		t.Fatalf("expected nack without requeue, got %+v", d)
	}
}

// EV-05: Run returns when the context is cancelled even while the broker is unreachable.
func TestRunStopsOnCancelWhileBrokerDown(t *testing.T) {
	cfg := DefaultConfig("amqp://guest:guest@127.0.0.1:1/")
	cfg.DialTimeout = 100 * time.Millisecond
	c := New(cfg, LogHandler(slog.New(slog.NewJSONHandler(io.Discard, nil))), slog.New(slog.NewJSONHandler(io.Discard, nil)))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { c.Run(ctx); close(done) }()
	time.Sleep(200 * time.Millisecond)
	if c.State() != StateDisconnected {
		t.Errorf("state = %s, want %s", c.State(), StateDisconnected)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop after cancel")
	}
}
