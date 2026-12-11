package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/jlduni/projectmetroasd/services/core/internal/events"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

type sentEvent struct {
	Type    string
	Payload map[string]any
}

// fakePublisher records the events and can simulate a broker that is down.
type fakePublisher struct {
	mu   sync.Mutex
	sent []sentEvent
	fail bool
}

func (p *fakePublisher) Publish(_ context.Context, eventType string, payload any) (events.Envelope, error) {
	env, err := events.NewEnvelope(eventType, payload, time.Now())
	if err != nil {
		return env, err
	}
	if p.fail {
		return env, errors.New("connect to broker: connection refused")
	}
	raw, err := json.Marshal(env.Payload)
	if err != nil {
		return env, err
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return env, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sent = append(p.sent, sentEvent{Type: eventType, Payload: decoded})
	return env, nil
}

func (p *fakePublisher) take(t *testing.T, f *authFixture) []sentEvent {
	t.Helper()
	f.auth.WaitForEvents()
	p.mu.Lock()
	defer p.mu.Unlock()
	sent := p.sent
	p.sent = nil
	return sent
}

// Spec 027: DE-01, DE-04, DE-06, DE-07.
func TestStaffDelayRouteAndEvents(t *testing.T) {
	f := setupAuth(t, "")
	RegisterNetwork(f.router.Group("/api"), f.db)
	publisher := &fakePublisher{}
	f.auth.SetPublisher(publisher)
	tripID := seedDisruptionTrip(t, f)
	base := "/api/trips/" + tripID
	body := map[string]any{"first_stop_schedule_id": "occurrence-3", "delay_minutes": 6, "description": "Traffic at Portagem"}

	f.request(t, "POST", base+"/delays", body, nil, http.StatusUnauthorized)
	f.request(t, "POST", "/api/auth/signup", authFields(testBuyer, testPassword), csrfHeaders(f.token(t)), http.StatusOK)
	f.login(t, testBuyer)
	f.request(t, "POST", base+"/delays", body, csrfHeaders(f.token(t)), http.StatusForbidden)
	f.cookie = nil
	f.login(t, testStaff)
	headers := csrfHeaders(f.token(t))
	f.request(t, "POST", base+"/delays", body, map[string]string{"Origin": testOrigin}, http.StatusForbidden)
	f.request(t, "POST", base+"/delays", map[string]any{"first_stop_schedule_id": "occurrence-3", "delay_minutes": -2, "description": "x"}, headers, http.StatusBadRequest)
	f.request(t, "POST", base+"/delays", map[string]any{"first_stop_schedule_id": "nope", "delay_minutes": 2, "description": "x"}, headers, http.StatusBadRequest)
	f.request(t, "POST", "/api/trips/unknown/delays", body, headers, http.StatusNotFound)
	if sent := publisher.take(t, f); len(sent) != 0 {
		t.Fatalf("rejected requests published %v", sent)
	}

	created := decode[store.DelayChange](t, f.request(t, "POST", base+"/delays", body, headers, http.StatusCreated))
	if created.TripStatus != "DELAYED" || created.DelayMinutes != 6 || created.Disruption == nil {
		t.Fatalf("created: %+v", created)
	}
	sent := publisher.take(t, f)
	if len(sent) != 1 || sent[0].Type != events.TripDelayed {
		t.Fatalf("events after delay: %+v", sent)
	}
	p := sent[0].Payload
	if p["disruption_id"] != created.Disruption.ID || p["disruption_type"] != "DELAY" || p["trip_instance_id"] != tripID ||
		p["delay_minutes"] != float64(6) || p["service_date"] != "2026-12-05" || p["description"] != "Traffic at Portagem" ||
		len(p["stop_ids"].([]any)) != 4 || p["line_id"] == "" || p["trip_template_id"] == "" || p["departure_time"] == "" {
		t.Fatalf("TripDelayed payload: %+v", p)
	}
	schedule := decode[store.TripStopSchedules](t, f.request(t, "GET", base+"/stop-schedules", nil, nil, http.StatusOK))
	if schedule.Stops[2].EstimatedArrival != "2026-12-05T08:26:00Z" || schedule.Stops[1].EstimatedArrival != "2026-12-05T08:10:00Z" {
		t.Fatalf("estimates: %+v", schedule.Stops)
	}

	// DE-04: the same update again answers 200 and publishes nothing.
	replay := decode[store.DelayChange](t, f.request(t, "POST", base+"/delays", body, headers, http.StatusOK))
	if replay.Disruption == nil || replay.Disruption.ID != created.Disruption.ID {
		t.Fatalf("replay: %+v", replay)
	}
	if sent := publisher.take(t, f); len(sent) != 0 {
		t.Fatalf("replay published %v", sent)
	}

	// DE-07: a broker that is down never fails the request.
	publisher.fail = true
	changed := decode[store.DelayChange](t, f.request(t, "POST", base+"/delays",
		map[string]any{"first_stop_schedule_id": "occurrence-3", "delay_minutes": 9, "description": "Worse"}, headers, http.StatusCreated))
	if changed.DelayMinutes != 9 || changed.Closed == nil {
		t.Fatalf("delay with broker down: %+v", changed)
	}
	publisher.take(t, f)
	publisher.fail = false

	ended := decode[store.DelayChange](t, f.request(t, "POST", base+"/delays",
		map[string]any{"first_stop_schedule_id": "occurrence-3", "delay_minutes": 0}, headers, http.StatusCreated))
	if ended.TripStatus != "NORMAL" || ended.Closed == nil {
		t.Fatalf("ended: %+v", ended)
	}
	sent = publisher.take(t, f)
	if len(sent) != 1 || sent[0].Type != events.DisruptionResolved || sent[0].Payload["disruption_id"] != changed.Disruption.ID ||
		sent[0].Payload["resolved_at"] == nil {
		t.Fatalf("events after delay end: %+v", sent)
	}

	history := decode[store.DisruptionHistory](t, f.request(t, "GET", base+"/disruptions", nil, nil, http.StatusOK))
	if len(history.Disruptions) != 2 || history.Disruptions[0].Type != "DELAY" {
		t.Fatalf("history lists delays: %+v", history)
	}

	// DE-06: cancellation, diversion and resolution events.
	cancel := decode[store.DisruptionChange](t, f.request(t, "POST", base+"/disruptions",
		store.DisruptionInput{Type: "CANCELLATION", FirstStopScheduleID: "occurrence-2", Description: "Road closed"}, headers, http.StatusCreated))
	sent = publisher.take(t, f)
	if len(sent) != 1 || sent[0].Type != events.TripCancelled {
		t.Fatalf("events after cancellation: %+v", sent)
	}
	cancelPayload := sent[0].Payload
	lines, err := f.db.Lines(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var wantCode string
	for _, line := range lines {
		if line.ID == p["line_id"] {
			wantCode = line.Code
		}
	}
	if wantCode == "" || cancelPayload["line_code"] != wantCode || cancelPayload["line_id"] != p["line_id"] ||
		cancelPayload["disruption_id"] != cancel.Disruption.ID || cancelPayload["departure_time"] != p["departure_time"] ||
		cancelPayload["service_date"] != p["service_date"] || cancelPayload["description"] != "Road closed" {
		t.Fatalf("TripCancelled payload: %+v, want line code %q", cancelPayload, wantCode)
	}
	f.request(t, "POST", base+"/delays", body, headers, http.StatusConflict)
	f.request(t, "POST", "/api/disruptions/"+cancel.Disruption.ID+"/resolve", map[string]string{"outcome": "KEEP_OUTCOME"}, headers, http.StatusOK)
	sent = publisher.take(t, f)
	if len(sent) != 1 || sent[0].Type != events.DisruptionResolved || sent[0].Payload["disruption_type"] != "CANCELLATION" {
		t.Fatalf("events after resolution: %+v", sent)
	}
}

func TestDiversionEventListsSkippedStops(t *testing.T) {
	f := setupAuth(t, "")
	publisher := &fakePublisher{}
	f.auth.SetPublisher(publisher)
	tripID := seedDisruptionTrip(t, f)
	lines, err := f.db.Lines(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	facts, err := f.db.EventFacts(context.Background(), tripID)
	if err != nil {
		t.Fatal(err)
	}
	var target string
	for _, line := range lines {
		if line.ID != facts.LineID {
			target = line.ID
			break
		}
	}
	f.login(t, testStaff)
	headers := csrfHeaders(f.token(t))
	f.request(t, "POST", "/api/trips/"+tripID+"/disruptions", store.DisruptionInput{
		Type: "DIVERSION", FirstStopScheduleID: "occurrence-2", Description: "Works",
		DestinationLineID: target, OmittedStopScheduleIDs: []string{"occurrence-3"},
	}, headers, http.StatusCreated)
	sent := publisher.take(t, f)
	if len(sent) != 1 || sent[0].Type != events.TripDiverted {
		t.Fatalf("events after diversion: %+v", sent)
	}
	skipped := sent[0].Payload["skipped_stop_ids"].([]any)
	if sent[0].Payload["diverted_to_line_id"] != target || len(skipped) != 1 || skipped[0] != facts.StopIDs[2] {
		t.Fatalf("TripDiverted payload: %+v", sent[0].Payload)
	}
}

// DE-10: resuming a late trip without delay ends the delay for passengers too.
func TestResumeWithoutDelayPublishesTheDelayResolution(t *testing.T) {
	f := setupAuth(t, "")
	RegisterNetwork(f.router.Group("/api"), f.db)
	publisher := &fakePublisher{}
	f.auth.SetPublisher(publisher)
	base := "/api/trips/" + seedDisruptionTrip(t, f)
	f.login(t, testStaff)
	headers := csrfHeaders(f.token(t))

	delay := decode[store.DelayChange](t, f.request(t, "POST", base+"/delays",
		map[string]any{"first_stop_schedule_id": "occurrence-2", "delay_minutes": 6, "description": "Traffic"}, headers, http.StatusCreated))
	cancel := decode[store.DisruptionChange](t, f.request(t, "POST", base+"/disruptions",
		store.DisruptionInput{Type: "CANCELLATION", FirstStopScheduleID: "occurrence-2", Description: "Road closed"}, headers, http.StatusCreated))
	f.request(t, "POST", "/api/disruptions/"+cancel.Disruption.ID+"/resolve", map[string]string{"outcome": "AWAITING_RESUME"}, headers, http.StatusOK)
	publisher.take(t, f)

	resumed := decode[store.DisruptionChange](t, f.request(t, "POST", "/api/disruptions/"+cancel.Disruption.ID+"/resume",
		map[string]any{"first_stop_schedule_id": "occurrence-2", "delay_minutes": 0}, headers, http.StatusOK))
	if resumed.TripStatus != "NORMAL" || resumed.ClosedDelay == nil || resumed.ClosedDelay.ID != delay.Disruption.ID {
		t.Fatalf("resumed: %+v", resumed)
	}
	sent := publisher.take(t, f)
	if len(sent) != 1 || sent[0].Type != events.DisruptionResolved || sent[0].Payload["disruption_id"] != delay.Disruption.ID ||
		sent[0].Payload["disruption_type"] != "DELAY" {
		t.Fatalf("events after resume: %+v", sent)
	}
}
