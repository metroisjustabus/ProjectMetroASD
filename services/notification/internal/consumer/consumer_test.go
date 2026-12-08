package consumer

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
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
	cfg := DefaultConfig("")
	cfg.RetryDelays = []time.Duration{time.Millisecond, time.Millisecond, time.Millisecond}
	return New(cfg, h, slog.New(slog.NewJSONHandler(io.Discard, nil)))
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

// EV-04, FT-02: a handler error that never goes away is nacked without requeue (→ DLQ) after the retries.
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

// countingHandler fails the first failures calls with err, then succeeds.
type countingHandler struct {
	calls, failures int
	err             error
}

func (h *countingHandler) Handle(context.Context, Envelope) error {
	h.calls++
	if h.calls <= h.failures {
		return h.err
	}
	return nil
}

// FT-02: a temporary error is retried; when a retry succeeds the message is acked.
func TestTemporaryErrorIsRetriedThenAcked(t *testing.T) {
	h := &countingHandler{failures: 2, err: errors.New("database is locked")}
	c := newTestConsumer(h)
	d := &fakeDelivery{}
	c.handle(context.Background(), []byte(validEnvelope), "m4", d)
	if h.calls != 3 || !d.acked || d.nacked {
		t.Fatalf("calls=%d delivery=%+v, want 3 calls and ack", h.calls, d)
	}
}

// FT-02, FT-11: first attempt + 3 retries, then DLQ, logged at ERROR with the attempts.
func TestRetriesAreBoundedAndLogged(t *testing.T) {
	h := &countingHandler{failures: 100, err: errors.New("database is locked")}
	logs := &bytes.Buffer{}
	cfg := DefaultConfig("")
	cfg.RetryDelays = []time.Duration{time.Millisecond, time.Millisecond, time.Millisecond}
	c := New(cfg, h, slog.New(slog.NewJSONHandler(logs, nil)))
	d := &fakeDelivery{}
	c.handle(context.Background(), []byte(validEnvelope), "m5", d)
	if h.calls != 4 || !d.nacked || d.requeued {
		t.Fatalf("calls=%d delivery=%+v, want 4 calls and nack without requeue", h.calls, d)
	}
	out := logs.String()
	for _, want := range []string{`"level":"ERROR"`, `"msg":"event handler failed after retries, sent to DLQ"`, `"attempts":4`, `"event_id":`, `"reason":"database is locked"`} {
		if !strings.Contains(out, want) {
			t.Errorf("log lacks %s: %s", want, out)
		}
	}
	if strings.Count(out, "will retry") != 3 {
		t.Errorf("want 3 retry warnings: %s", out)
	}
}

// FT-01: a permanent error is not retried.
func TestPermanentErrorIsNotRetried(t *testing.T) {
	h := &countingHandler{failures: 100, err: Permanent(errors.New("payload breaks the contract"))}
	c := newTestConsumer(h)
	d := &fakeDelivery{}
	c.handle(context.Background(), []byte(validEnvelope), "m6", d)
	if h.calls != 1 || !d.nacked || d.requeued {
		t.Fatalf("calls=%d delivery=%+v, want 1 call and nack without requeue", h.calls, d)
	}
}

func TestIsPermanent(t *testing.T) {
	base := errors.New("x")
	if IsPermanent(base) || !IsPermanent(Permanent(base)) || !IsPermanent(errors.Join(errors.New("ctx"), Permanent(base))) {
		t.Error("IsPermanent misclassifies")
	}
	if Permanent(nil) != nil {
		t.Error("Permanent(nil) must be nil")
	}
	if !errors.Is(Permanent(base), base) {
		t.Error("Permanent must keep the wrapped error")
	}
}

// FT-03: shutting down while waiting for a retry returns the message to the queue, not the DLQ.
func TestShutdownDuringRetryRequeues(t *testing.T) {
	h := &countingHandler{failures: 100, err: errors.New("database is locked")}
	cfg := DefaultConfig("")
	cfg.RetryDelays = []time.Duration{time.Hour}
	c := New(cfg, h, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	ctx, cancel := context.WithCancel(context.Background())
	d := &fakeDelivery{}
	done := make(chan struct{})
	go func() { c.handle(ctx, []byte(validEnvelope), "m7", d); close(done) }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("handle did not return after cancel")
	}
	if !d.nacked || !d.requeued || d.acked {
		t.Fatalf("delivery=%+v, want nack with requeue", d)
	}
}

// FT-10: no connection → no DLQ count.
func TestDeadLetterCountWithoutBroker(t *testing.T) {
	if _, ok := newTestConsumer(LogHandler(slog.New(slog.NewJSONHandler(io.Discard, nil)))).DeadLetterCount(); ok {
		t.Error("DeadLetterCount must report not ok without a connection")
	}
}
