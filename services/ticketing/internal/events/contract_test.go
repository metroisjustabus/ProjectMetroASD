package events

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func TestEventEnvelopeContract(t *testing.T) {
	contractsDir, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "contracts", "events"))
	if err != nil {
		t.Fatalf("failed to get abs path: %v", err)
	}

	compiler := jsonschema.NewCompiler()
	addSchema := func(filename string) {
		path := filepath.Join(contractsDir, filename)
		schemaBytes, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("failed to read schema %s: %v", filename, err)
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaBytes))
		if err != nil {
			t.Fatalf("failed to parse schema %s: %v", filename, err)
		}
		uri := "file://" + filepath.ToSlash(path)
		if err := compiler.AddResource(uri, doc); err != nil {
			t.Fatalf("failed to add schema %s: %v", filename, err)
		}
	}

	schemas := []string{
		"envelope.json", "TripDelayed.json", "TripCancelled.json",
		"TripDiverted.json", "DisruptionResolved.json",
		"TicketPurchased.json", "TicketExpired.json",
	}
	for _, s := range schemas {
		addSchema(s)
	}

	envelopePath := filepath.Join(contractsDir, "envelope.json")
	schema, err := compiler.Compile("file://" + filepath.ToSlash(envelopePath))
	if err != nil {
		t.Fatalf("failed to compile schema: %v", err)
	}

	// Use the exact payload required by the TicketPurchased contract
	payload := map[string]any{
		"ticket_id":           "00000000-0000-0000-0000-000000000001",
		"user_id":             "00000000-0000-0000-0000-000000000002",
		"ticket_type_id":      "00000000-0000-0000-0000-000000000003",
		"purchase_timestamp":  "2026-12-11T08:00:00Z",
		"valid_until":         "2026-12-11T10:00:00Z",
		"line_restriction_id": nil,
		"remaining_journeys":  1,
	}

	env, err := NewEnvelope(TicketPurchased, payload, time.Now())
	if err != nil {
		t.Fatalf("failed to create envelope: %v", err)
	}

	envJSON, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("failed to marshal envelope: %v", err)
	}

	var docVal any
	if err := json.Unmarshal(envJSON, &docVal); err != nil {
		t.Fatalf("failed to unmarshal envelope: %v", err)
	}

	if err := schema.Validate(docVal); err != nil {
		t.Errorf("valid event failed schema validation: %v\nJSON: %s", err, string(envJSON))
	}
}
