//go:build integration

package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
)

func TestIntegrationRejectInvalidEventToDLQ(t *testing.T) {
	url := brokerURL(t)
	ch := setup(t, url)

	// 1. Publish an event with a missing schema payload
	invalidEvent := map[string]any{
		"event_id":       "00000000-0000-0000-0000-000000000000",
		"event_type":     "TripDelayed",
		"schema_version": 1,
		"occurred_at":    "2026-12-11T00:00:00Z",
		"producer":       "core",
		"payload":        map[string]any{}, // Missing required fields
	}
	bodyBytes, _ := json.Marshal(invalidEvent)
	publish(t, ch, "TripDelayed", string(bodyBytes))

	// 2. Start the consumer with a handler that validates the payload
	h := HandlerFunc(func(ctx context.Context, env Envelope) error {
		// env.Payload is json.RawMessage, so we unmarshal it to check if it's empty
		var payloadMap map[string]any
		if err := json.Unmarshal(env.Payload, &payloadMap); err != nil {
			return Permanent(fmt.Errorf("invalid payload JSON: %v", err))
		}
		if len(payloadMap) == 0 {
			return Permanent(fmt.Errorf("invalid payload: missing required fields"))
		}
		return nil
	})
	_ = startConsumer(t, url, h)

	// 3. Wait for the DLQ to receive the message
	waitFor(t, "message in DLQ", func() bool {
		msg, ok, err := ch.Get(DeadLetterQueue, true)
		if err != nil || !ok {
			return false
		}
		t.Logf("Successfully found invalid event in DLQ: %s", string(msg.Body))
		return true
	})
}
