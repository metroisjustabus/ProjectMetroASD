package consumer

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// examplesDir holds the contract examples (contracts/events/examples), validated against the
// JSON Schemas in spec 011.
const examplesDir = "../../../../contracts/events/examples"

// EV-02, EV-04: every contract example is a valid envelope.
func TestParseEnvelopeAcceptsContractExamples(t *testing.T) {
	for _, eventType := range EventTypes() {
		t.Run(eventType, func(t *testing.T) {
			body, err := os.ReadFile(filepath.Join(examplesDir, eventType+".json"))
			if err != nil {
				t.Fatalf("read example: %v", err)
			}
			env, err := ParseEnvelope(body)
			if err != nil {
				t.Fatalf("expected valid envelope, got %v", err)
			}
			if env.EventType != eventType {
				t.Errorf("event_type = %q, want %q", env.EventType, eventType)
			}
		})
	}
}

const validEnvelope = `{"event_id":"0b6e3a4c-1d2f-4a5b-8c6d-7e8f9a0b1c2d","event_type":"TripDelayed","schema_version":1,"occurred_at":"2026-12-11T08:25:00Z","producer":"core","payload":{"delay_minutes":10}}`

// EV-04: each kind of broken envelope is rejected with ErrInvalidEnvelope (it goes to the DLQ).
func TestParseEnvelopeRejectsInvalidMessages(t *testing.T) {
	if _, err := ParseEnvelope([]byte(validEnvelope)); err != nil {
		t.Fatalf("baseline envelope should be valid: %v", err)
	}
	cases := map[string]string{
		"not json":        `hello`,
		"unknown field":   strings.Replace(validEnvelope, `"producer"`, `"extra":1,"producer"`, 1),
		"bad event_id":    strings.Replace(validEnvelope, `0b6e3a4c-1d2f-4a5b-8c6d-7e8f9a0b1c2d`, `abc`, 1),
		"unknown type":    strings.Replace(validEnvelope, `TripDelayed`, `TripTeleported`, 1),
		"wrong producer":  strings.Replace(validEnvelope, `"producer":"core"`, `"producer":"ticketing"`, 1),
		"schema version":  strings.Replace(validEnvelope, `"schema_version":1`, `"schema_version":2`, 1),
		"no occurred_at":  strings.Replace(validEnvelope, `"occurred_at":"2026-12-11T08:25:00Z",`, ``, 1),
		"bad occurred_at": strings.Replace(validEnvelope, `2026-12-11T08:25:00Z`, `yesterday`, 1),
		"null payload":    strings.Replace(validEnvelope, `{"delay_minutes":10}`, `null`, 1),
		"array payload":   strings.Replace(validEnvelope, `{"delay_minutes":10}`, `[]`, 1),
		"missing payload": strings.Replace(validEnvelope, `,"payload":{"delay_minutes":10}`, ``, 1),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseEnvelope([]byte(body)); !errors.Is(err, ErrInvalidEnvelope) {
				t.Errorf("expected ErrInvalidEnvelope, got %v", err)
			}
		})
	}
}
