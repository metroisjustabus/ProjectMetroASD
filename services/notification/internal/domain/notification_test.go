package domain

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func examplePayload(t *testing.T, eventType string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("../../../../contracts/events/examples", eventType+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var env struct {
		Payload map[string]any `json:"payload"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatal(err)
	}
	return env.Payload
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// MAT-05: every contract example parses, with the right notification and preference type.
func TestParseDisruptionEventExamples(t *testing.T) {
	want := map[string][2]string{
		"TripDelayed":        {NotificationDelay, DisruptionDelay},
		"TripCancelled":      {NotificationCancellation, DisruptionCancellation},
		"TripDiverted":       {NotificationDiversion, DisruptionDiversion},
		"DisruptionResolved": {NotificationResolved, DisruptionDelay}, // example resolves a DELAY
	}
	for eventType, w := range want {
		ev, err := ParseDisruptionEvent(eventType, mustJSON(t, examplePayload(t, eventType)))
		if err != nil {
			t.Fatalf("%s: %v", eventType, err)
		}
		if ev.NotificationType != w[0] || ev.PreferenceType != w[1] {
			t.Errorf("%s: types %s/%s, want %s/%s", eventType, ev.NotificationType, ev.PreferenceType, w[0], w[1])
		}
	}
	if IsDisruptionEvent("TicketPurchased") || !IsDisruptionEvent("TripDelayed") {
		t.Error("IsDisruptionEvent is wrong")
	}
}

// MAT-05: payloads that break the contract are rejected (the event goes to the DLQ).
func TestParseDisruptionEventRejects(t *testing.T) {
	cases := map[string]struct {
		event  string
		mutate func(p map[string]any)
	}{
		"wrong type for event":    {"TripDelayed", func(p map[string]any) { p["disruption_type"] = "CANCELLATION" }},
		"unknown disruption type": {"DisruptionResolved", func(p map[string]any) { p["disruption_type"] = "STRIKE" }},
		"missing delay_minutes":   {"TripDelayed", func(p map[string]any) { delete(p, "delay_minutes") }},
		"negative delay":          {"TripDelayed", func(p map[string]any) { p["delay_minutes"] = -5 }},
		"delay on cancel":         {"TripCancelled", func(p map[string]any) { p["delay_minutes"] = 3 }},
		"missing skipped stops":   {"TripDiverted", func(p map[string]any) { delete(p, "skipped_stop_ids") }},
		"missing resolved_at":     {"DisruptionResolved", func(p map[string]any) { delete(p, "resolved_at") }},
		"unknown field":           {"TripCancelled", func(p map[string]any) { p["platform"] = 2 }},
		"line code on delay":      {"TripDelayed", func(p map[string]any) { p["line_code"] = "L2" }},
		"bad line code":           {"TripCancelled", func(p map[string]any) { p["line_code"] = " " }},
		"null line code":          {"TripCancelled", func(p map[string]any) { p["line_code"] = nil }},
		"bad line id":             {"TripCancelled", func(p map[string]any) { p["line_id"] = "L1" }},
		"bad stop id":             {"TripCancelled", func(p map[string]any) { p["stop_ids"] = []string{"S1"} }},
		"missing stop_ids":        {"TripCancelled", func(p map[string]any) { delete(p, "stop_ids") }},
		"bad date":                {"TripCancelled", func(p map[string]any) { p["service_date"] = "11/12/2026" }},
		"bad departure time":      {"TripCancelled", func(p map[string]any) { p["departure_time"] = "8h30" }},
		"missing disruption id":   {"TripCancelled", func(p map[string]any) { delete(p, "disruption_id") }},
		"ticket event as payload": {"TicketPurchased", func(map[string]any) {}},
	}
	for name, c := range cases {
		base := "TripCancelled"
		if IsDisruptionEvent(c.event) {
			base = c.event
		}
		p := examplePayload(t, base)
		c.mutate(p)
		if _, err := ParseDisruptionEvent(c.event, mustJSON(t, p)); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: expected ErrInvalid, got %v", name, err)
		}
	}
}

// PR #58/#60 review: a stop list sent as null (an empty Go slice from the producer) is read as
// empty, so the event is still processed instead of going to the DLQ.
func TestParseDisruptionEventAcceptsNullLists(t *testing.T) {
	for _, eventType := range []string{"TripDelayed", "TripCancelled", "TripDiverted", "DisruptionResolved"} {
		p := examplePayload(t, eventType)
		p["stop_ids"] = nil
		ev, err := ParseDisruptionEvent(eventType, mustJSON(t, p))
		if err != nil {
			t.Fatalf("%s with stop_ids null: %v", eventType, err)
		}
		if ev.Payload.StopIDs == nil || len(ev.Payload.StopIDs) != 0 {
			t.Errorf("%s: stop_ids = %#v, want empty", eventType, ev.Payload.StopIDs)
		}
	}

	p := examplePayload(t, "TripDiverted")
	p["skipped_stop_ids"] = nil
	ev, err := ParseDisruptionEvent("TripDiverted", mustJSON(t, p))
	if err != nil {
		t.Fatalf("TripDiverted with skipped_stop_ids null: %v", err)
	}
	if ev.Payload.SkippedStopIDs == nil || len(ev.Payload.SkippedStopIDs) != 0 {
		t.Errorf("skipped_stop_ids = %#v, want empty", ev.Payload.SkippedStopIDs)
	}
	if _, msg := ev.Text(); strings.Contains(msg, "will not be served") {
		t.Errorf("message %q mentions skipped stops, but there are none", msg)
	}
}

// MAT-01: ids are lower-cased so they compare equal to stored subscription targets.
func TestParseDisruptionEventNormalisesIDs(t *testing.T) {
	p := examplePayload(t, "TripCancelled")
	p["line_id"] = strings.ToUpper(p["line_id"].(string))
	ev, err := ParseDisruptionEvent("TripCancelled", mustJSON(t, p))
	if err != nil || ev.Payload.LineID != strings.ToLower(p["line_id"].(string)) {
		t.Errorf("line id %q, %v", ev.Payload.LineID, err)
	}
}

// MAT-04, MI-09: English texts built from the payload; dedup key format.
func TestTextAndKey(t *testing.T) {
	cases := map[string][2]string{
		"TripDelayed":        {"Trip delayed", "The 08:30 trip on 2026-12-11 is running 10 minutes late."},
		"TripCancelled":      {"Trip cancelled", "The 08:30 trip on line L2 on 2026-12-11 has been cancelled."},
		"TripDiverted":       {"Trip diverted", "The 08:30 trip on 2026-12-11 is diverted; 1 stop(s) will not be served."},
		"DisruptionResolved": {"Disruption resolved", "The delay affecting the 08:30 trip on 2026-12-11 is over."},
	}
	for eventType, w := range cases {
		ev, err := ParseDisruptionEvent(eventType, mustJSON(t, examplePayload(t, eventType)))
		if err != nil {
			t.Fatal(err)
		}
		title, msg := ev.Text()
		if title != w[0] || !strings.HasPrefix(msg, w[1]) {
			t.Errorf("%s: %q / %q", eventType, title, msg)
		}
	}
	if k := DeduplicationKey("u1", "d1", NotificationDelay); k != "u1:d1:DELAY" {
		t.Errorf("key %q", k)
	}
}

// Spec 015 WN-01: the type is the last part of the deduplication key.
func TestNotificationType(t *testing.T) {
	for _, typ := range []string{NotificationDelay, NotificationCancellation, NotificationDiversion, NotificationResolved} {
		n := Notification{DeduplicationKey: DeduplicationKey("u1", "d1", typ)}
		if n.Type() != typ {
			t.Errorf("Type() = %q, want %q", n.Type(), typ)
		}
	}
	if (Notification{}).Type() != "" {
		t.Error("empty key must give an empty type")
	}
}
