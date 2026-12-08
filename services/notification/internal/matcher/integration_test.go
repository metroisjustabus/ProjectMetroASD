//go:build integration

package matcher

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"sync/atomic"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/jlduni/projectmetroasd/services/notification/internal/consumer"
	"github.com/jlduni/projectmetroasd/services/notification/internal/domain"
)

// MAT-07: through a real RabbitMQ, the same TripDelayed published twice (as an at-least-once
// redelivery would) produces one notification. Run with -tags=integration and RABBITMQ_URL.
func TestIntegrationDuplicatePublishNotifiesOnce(t *testing.T) {
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		t.Skip("RABBITMQ_URL not set")
	}
	f := newFixture(t)
	f.subscribe(alice, domain.TargetLine, lineID)

	ch, ctx := startBroker(t, url, f.matcher)

	body, err := os.ReadFile("../../../../contracts/events/examples/TripDelayed.json")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := ch.PublishWithContext(ctx, consumer.Exchange, "TripDelayed", false, false, amqp.Publishing{
			ContentType: "application/json", DeliveryMode: amqp.Persistent, Body: body,
		}); err != nil {
			t.Fatal(err)
		}
	}

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		q, err := ch.QueueDeclarePassive(consumer.Queue, true, false, false, false, amqp.Table{"x-dead-letter-exchange": consumer.DeadLetterExchange})
		if err == nil && q.Messages == 0 && len(f.notifications(alice)) == 1 {
			time.Sleep(300 * time.Millisecond) // let a possible second delivery finish
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if n := len(f.notifications(alice)); n != 1 {
		t.Fatalf("%d notifications, want 1", n)
	}
}

// startBroker purges the queues, starts a consumer with handler and returns a channel to publish on.
func startBroker(t *testing.T, url string, handler consumer.Handler) (*amqp.Channel, context.Context) {
	t.Helper()
	conn, err := amqp.Dial(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	if err := consumer.DeclareTopology(ch); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{consumer.Queue, consumer.DeadLetterQueue} {
		if _, err := ch.QueuePurge(q, false); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	c := consumer.New(consumer.DefaultConfig(url), handler, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	go c.Run(ctx)
	return ch, ctx
}

// FT-02, FT-04: the handler stores the notifications and then fails (as if it crashed before the
// ack). The consumer retries, the matcher recognises the event, and the passenger has one
// notification; nothing reaches the DLQ.
func TestIntegrationRetryAfterPartialFailureNotifiesOnce(t *testing.T) {
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		t.Skip("RABBITMQ_URL not set")
	}
	f := newFixture(t)
	f.subscribe(alice, domain.TargetLine, lineID)
	var calls atomic.Int32
	handler := consumer.HandlerFunc(func(ctx context.Context, env consumer.Envelope) error {
		if err := f.matcher.Handle(ctx, env); err != nil {
			return err
		}
		if calls.Add(1) == 1 {
			return errors.New("simulated failure after commit")
		}
		return nil
	})
	ch, ctx := startBroker(t, url, handler)
	body, err := os.ReadFile("../../../../contracts/events/examples/TripDelayed.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.PublishWithContext(ctx, consumer.Exchange, "TripDelayed", false, false, amqp.Publishing{
		ContentType: "application/json", DeliveryMode: amqp.Persistent, Body: body,
	}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) && calls.Load() < 2 {
		time.Sleep(50 * time.Millisecond)
	}
	if calls.Load() != 2 {
		t.Fatalf("handler ran %d times, want 2 (one retry)", calls.Load())
	}
	if n := len(f.notifications(alice)); n != 1 {
		t.Errorf("%d notifications, want 1", n)
	}
	time.Sleep(200 * time.Millisecond)
	if q, err := ch.QueueDeclarePassive(consumer.DeadLetterQueue, true, false, false, false, nil); err != nil || q.Messages != 0 {
		t.Errorf("DLQ = %+v, %v; want empty", q, err)
	}
}
