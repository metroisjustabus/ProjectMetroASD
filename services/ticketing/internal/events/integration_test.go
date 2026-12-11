//go:build integration

package events

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// EV-06: run with -tags=integration and RABBITMQ_URL set (CI job integration-broker).
func TestIntegrationPublishReachesExchange(t *testing.T) {
	url := os.Getenv("RABBITMQ_URL")
	if url == "" {
		t.Skip("RABBITMQ_URL not set")
	}
	conn, err := amqp.Dial(url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.ExchangeDeclare(Exchange, "topic", true, false, false, false, nil); err != nil {
		t.Fatal(err)
	}
	q, err := ch.QueueDeclare("", false, true, true, false, nil) // private test queue
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.QueueBind(q.Name, TicketPurchased, Exchange, false, nil); err != nil {
		t.Fatal(err)
	}
	msgs, err := ch.Consume(q.Name, "", true, true, false, false, nil)
	if err != nil {
		t.Fatal(err)
	}

	p := NewPublisher(url, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	defer p.Close()
	sent, err := p.Publish(context.Background(), TicketPurchased, map[string]any{"probe": true})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}

	select {
	case m := <-msgs:
		if m.MessageId != sent.EventID || m.RoutingKey != TicketPurchased || m.DeliveryMode != amqp.Persistent {
			t.Errorf("unexpected message properties: id=%q key=%q mode=%d", m.MessageId, m.RoutingKey, m.DeliveryMode)
		}
		var env map[string]any
		if err := json.Unmarshal(m.Body, &env); err != nil {
			t.Fatal(err)
		}
		if env["event_id"] != sent.EventID || env["producer"] != Producer || env["schema_version"] != float64(1) {
			t.Errorf("unexpected envelope %v", env)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("message not received")
	}

	// The publisher reconnects by itself after its connection is dropped.
	p.mu.Lock()
	p.conn.Close()
	p.mu.Unlock()
	if _, err := p.Publish(context.Background(), TicketPurchased, map[string]any{"probe": 2}); err != nil {
		t.Fatalf("publish after reconnect: %v", err)
	}
}
