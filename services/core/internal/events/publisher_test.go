package events

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"testing"
	"time"
)

var uuidV4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// EV-03: the envelope gets a new UUID, the contract constants and occurred_at in UTC.
func TestNewEnvelope(t *testing.T) {
	lisbon := time.FixedZone("WEST", 3600)
	now := time.Date(2026, 7, 1, 9, 30, 0, 0, lisbon)
	a, err := NewEnvelope(TripDelayed, map[string]any{}, now)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := NewEnvelope(TripDelayed, map[string]any{}, now)
	if !uuidV4.MatchString(a.EventID) || a.EventID == b.EventID {
		t.Errorf("event ids %q, %q must be distinct UUID v4", a.EventID, b.EventID)
	}
	if a.Producer != Producer || a.SchemaVersion != 1 || a.EventType != TripDelayed {
		t.Errorf("unexpected envelope %+v", a)
	}
	if a.OccurredAt.Location() != time.UTC || !a.OccurredAt.Equal(now) {
		t.Errorf("occurred_at = %v, want %v in UTC", a.OccurredAt, now)
	}
}

func TestNewEnvelopeRejectsOtherServicesEvents(t *testing.T) {
	for _, other := range []string{"TripTeleported", "", "TicketPurchased"} {
		if _, err := NewEnvelope(other, nil, time.Now()); !errors.Is(err, ErrUnknownEventType) {
			t.Errorf("NewEnvelope(%q) error = %v, want ErrUnknownEventType", other, err)
		}
	}
}

// EV-02: the Go payload types use exactly the field names of the contract examples.
func TestPayloadTypesMatchContractExamples(t *testing.T) {
	payloads := map[string]func() any{
		TripDelayed:        func() any { return &TripDelayedPayload{} },
		TripCancelled:      func() any { return &TripCancelledPayload{} },
		TripDiverted:       func() any { return &TripDivertedPayload{} },
		DisruptionResolved: func() any { return &DisruptionResolvedPayload{} },
	}
	for eventType, newPayload := range payloads {
		t.Run(eventType, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join("../../../../contracts/events/examples", eventType+".json"))
			if err != nil {
				t.Fatal(err)
			}
			var example struct {
				Payload json.RawMessage `json:"payload"`
			}
			if err := json.Unmarshal(raw, &example); err != nil {
				t.Fatal(err)
			}
			typed := newPayload()
			dec := json.NewDecoder(bytes.NewReader(example.Payload))
			dec.DisallowUnknownFields()
			if err := dec.Decode(typed); err != nil {
				t.Fatalf("example payload does not fit the Go type: %v", err)
			}
			again, _ := json.Marshal(typed)
			var want, got any
			_ = json.Unmarshal(example.Payload, &want)
			_ = json.Unmarshal(again, &got)
			if !reflect.DeepEqual(want, got) {
				t.Errorf("round trip changed the payload\nwant %v\ngot  %v", want, got)
			}
		})
	}
}

// EV-03, NFR1/NFR2: with the broker unreachable Publish fails fast instead of hanging.
func TestPublishFailsFastWhenBrokerDown(t *testing.T) {
	p := NewPublisher("amqp://guest:guest@127.0.0.1:1/", slog.New(slog.NewJSONHandler(io.Discard, nil)))
	defer p.Close()
	start := time.Now()
	_, err := p.Publish(context.Background(), TripDelayed, map[string]any{})
	if err == nil {
		t.Fatal("expected an error with no broker")
	}
	if elapsed := time.Since(start); elapsed > DefaultTimeout+time.Second {
		t.Errorf("Publish took %v, want at most about %v", elapsed, DefaultTimeout)
	}
}
