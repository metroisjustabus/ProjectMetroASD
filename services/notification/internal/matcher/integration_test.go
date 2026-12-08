//go:build integration

package matcher

import (
	"context"
	"io"
	"log/slog"
	"os"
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

	conn, err := amqp.Dial(url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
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
	defer cancel()
	c := consumer.New(consumer.DefaultConfig(url), f.matcher, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	go c.Run(ctx)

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
