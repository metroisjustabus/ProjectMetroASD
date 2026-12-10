//go:build integration

package api

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"os"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/jlduni/projectmetroasd/services/core/internal/events"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

// Spec 027 T4: a staff delay accepted by the Core reaches the broker as TripDelayed (FR9, NFR6).
// Run with -tags=integration and RABBITMQ_URL set (CI job integration-broker).
func TestIntegrationStaffDelayPublishesTripDelayed(t *testing.T) {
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
	if err := ch.ExchangeDeclare(events.Exchange, "topic", true, false, false, false, nil); err != nil {
		t.Fatal(err)
	}
	q, err := ch.QueueDeclare("", false, true, true, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.QueueBind(q.Name, events.TripDelayed, events.Exchange, false, nil); err != nil {
		t.Fatal(err)
	}
	msgs, err := ch.Consume(q.Name, "", true, true, false, false, nil)
	if err != nil {
		t.Fatal(err)
	}

	f := setupAuth(t, "")
	publisher := events.NewPublisher(url, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	defer publisher.Close()
	f.auth.SetPublisher(publisher)
	tripID := seedDisruptionTrip(t, f)
	f.login(t, testStaff)
	change := decode[store.DelayChange](t, f.request(t, "POST", "/api/trips/"+tripID+"/delays",
		map[string]any{"first_stop_schedule_id": "occurrence-2", "delay_minutes": 5, "description": "Traffic"},
		csrfHeaders(f.token(t)), http.StatusCreated))

	select {
	case m := <-msgs:
		var env struct {
			EventType string         `json:"event_type"`
			Producer  string         `json:"producer"`
			Payload   map[string]any `json:"payload"`
		}
		if err := json.Unmarshal(m.Body, &env); err != nil {
			t.Fatal(err)
		}
		if env.EventType != events.TripDelayed || env.Producer != "core" ||
			env.Payload["disruption_id"] != change.Disruption.ID || env.Payload["trip_instance_id"] != tripID ||
			env.Payload["delay_minutes"] != float64(5) {
			t.Fatalf("unexpected event: %+v", env)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("TripDelayed not received")
	}
}
