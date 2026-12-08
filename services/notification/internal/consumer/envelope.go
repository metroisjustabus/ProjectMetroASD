package consumer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"
)

// Envelope is the common wrapper of every event (contracts/events/envelope.json, spec 011).
type Envelope struct {
	EventID       string          `json:"event_id"`
	EventType     string          `json:"event_type"`
	SchemaVersion int             `json:"schema_version"`
	OccurredAt    time.Time       `json:"occurred_at"`
	Producer      string          `json:"producer"`
	Payload       json.RawMessage `json:"payload"`
}

// SchemaVersion is the only envelope version this consumer understands.
const SchemaVersion = 1

// eventProducers maps each known event type to the service allowed to publish it.
var eventProducers = map[string]string{
	"TripDelayed":        "core",
	"TripCancelled":      "core",
	"TripDiverted":       "core",
	"DisruptionResolved": "core",
	"TicketPurchased":    "ticketing",
	"TicketExpired":      "ticketing",
}

// EventTypes lists the routing keys Notification subscribes to.
func EventTypes() []string {
	return []string{"TripDelayed", "TripCancelled", "TripDiverted", "DisruptionResolved", "TicketPurchased", "TicketExpired"}
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// ErrInvalidEnvelope marks a message that can never be processed; it goes to the DLQ (EV-04).
var ErrInvalidEnvelope = errors.New("invalid event envelope")

// ParseEnvelope decodes and checks the envelope fields. It does not check the payload fields:
// that is the job of the handler that understands each event type (#28).
func ParseEnvelope(body []byte) (Envelope, error) {
	var env Envelope
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&env); err != nil {
		return env, fmt.Errorf("%w: %v", ErrInvalidEnvelope, err)
	}
	if !uuidPattern.MatchString(env.EventID) {
		return env, fmt.Errorf("%w: event_id %q is not a UUID", ErrInvalidEnvelope, env.EventID)
	}
	producer, known := eventProducers[env.EventType]
	if !known {
		return env, fmt.Errorf("%w: unknown event_type %q", ErrInvalidEnvelope, env.EventType)
	}
	if env.Producer != producer {
		return env, fmt.Errorf("%w: %s must be published by %s, not %q", ErrInvalidEnvelope, env.EventType, producer, env.Producer)
	}
	if env.SchemaVersion != SchemaVersion {
		return env, fmt.Errorf("%w: unsupported schema_version %d", ErrInvalidEnvelope, env.SchemaVersion)
	}
	if env.OccurredAt.IsZero() {
		return env, fmt.Errorf("%w: occurred_at is missing", ErrInvalidEnvelope)
	}
	if len(env.Payload) == 0 || env.Payload[0] != '{' {
		return env, fmt.Errorf("%w: payload must be a JSON object", ErrInvalidEnvelope)
	}
	return env, nil
}
