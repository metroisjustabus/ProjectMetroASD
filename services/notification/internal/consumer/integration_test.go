//go:build integration

package consumer

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Integration tests (EV-06) need a real RabbitMQ: run with -tags=integration and RABBITMQ_URL set.
// CI runs them in the integration-broker job.

func brokerURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		t.Skip("RABBITMQ_URL not set")
	}
	return url
}

// setup declares the topology and empties both queues so each test starts clean.
func setup(t *testing.T, url string) *amqp.Channel {
	t.Helper()
	conn, err := amqp.Dial(url)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	ch, err := conn.Channel()
	if err != nil {
		t.Fatalf("channel: %v", err)
	}
	if err := DeclareTopology(ch); err != nil {
		t.Fatalf("declare: %v", err)
	}
	for _, q := range []string{Queue, DeadLetterQueue} {
		if _, err := ch.QueuePurge(q, false); err != nil {
			t.Fatalf("purge %s: %v", q, err)
		}
	}
	return ch
}

func publish(t *testing.T, ch *amqp.Channel, routingKey, body string) {
	t.Helper()
	err := ch.PublishWithContext(context.Background(), Exchange, routingKey, false, false, amqp.Publishing{
		ContentType: "application/json", DeliveryMode: amqp.Persistent, Body: []byte(body),
	})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
}

func startConsumer(t *testing.T, url string, h Handler) *Consumer {
	t.Helper()
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	c := New(DefaultConfig(url), h, logger)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go c.Run(ctx)
	waitFor(t, "consumer connected", func() bool { return c.State() == StateConnected })
	return c
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// EV-04: a valid event published to metro.events reaches the handler and leaves the queue.
func TestIntegrationPublishedEventIsConsumed(t *testing.T) {
	url := brokerURL(t)
	ch := setup(t, url)
	got := make(chan Envelope, 1)
	startConsumer(t, url, HandlerFunc(func(_ context.Context, env Envelope) error { got <- env; return nil }))

	publish(t, ch, "TripDelayed", validEnvelope)

	select {
	case env := <-got:
		if env.EventID != "0b6e3a4c-1d2f-4a5b-8c6d-7e8f9a0b1c2d" {
			t.Errorf("unexpected event %+v", env)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("event was not consumed")
	}
	waitFor(t, "queue empty", func() bool {
		q, err := ch.QueueDeclarePassive(Queue, true, false, false, false, amqp.Table{"x-dead-letter-exchange": DeadLetterExchange})
		return err == nil && q.Messages == 0
	})
}

// EV-04: an invalid message is not lost: it ends up in the dead-letter queue.
func TestIntegrationInvalidEventGoesToDLQ(t *testing.T) {
	url := brokerURL(t)
	ch := setup(t, url)
	startConsumer(t, url, LogHandler(slog.New(slog.NewJSONHandler(io.Discard, nil))))

	publish(t, ch, "TripDelayed", `{"not":"an envelope"}`)

	var msg amqp.Delivery
	waitFor(t, "message in DLQ", func() bool {
		m, ok, err := ch.Get(DeadLetterQueue, true)
		if err != nil || !ok {
			return false
		}
		msg = m
		return true
	})
	if string(msg.Body) != `{"not":"an envelope"}` {
		t.Errorf("unexpected DLQ body %q", msg.Body)
	}
}
