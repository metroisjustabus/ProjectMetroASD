package matcher

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jlduni/projectmetroasd/services/notification/internal/consumer"
	"github.com/jlduni/projectmetroasd/services/notification/internal/delivery"
	"github.com/jlduni/projectmetroasd/services/notification/internal/domain"
	"github.com/jlduni/projectmetroasd/services/notification/internal/store"
)

// Ids from contracts/events/examples (all four disruption examples share them).
const (
	lineID   = "3c4d5e6f-7a8b-4c9d-8e1f-2a3b4c5d6e7f"
	stopID   = "5e6f7a8b-9c0d-4e1f-8a3b-4c5d6e7f8091"
	tmplID   = "2b3c4d5e-6f7a-4b8c-9d0e-1f2a3b4c5d6e"
	instID   = "1a2b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d"
	disrID   = "6f1c2a8e-3b4d-4e5f-9a6b-7c8d9e0f1a2b"
	otherID  = "7e8f9a0b-1c2d-4e3f-8a4b-5c6d7e8f9a0b"
	alice    = "8b9c0d1e-2f3a-4b4c-9d5e-6f7a8b9c0d1e"
	bob      = "9c0d1e2f-3a4b-4c5d-8e6f-7a8b9c0d1e2f"
	carol    = "0d1e2f3a-4b5c-4d6e-8f7a-8b9c0d1e2f3a"
	dave     = "1e2f3a4b-5c6d-4e7f-8a8b-9c0d1e2f3a4b"
	outsider = "2f3a4b5c-6d7e-4f8a-9b9c-0d1e2f3a4b5c"
)

var t0 = time.Date(2026, 12, 11, 8, 25, 0, 0, time.UTC)

type fixture struct {
	t       *testing.T
	store   *store.Store
	matcher *Matcher
	logs    *bytes.Buffer
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "n.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	logs := &bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(&syncWriter{w: logs}, nil))
	clock := func() time.Time { return t0 }
	dispatcher := delivery.NewDispatcher(st, map[string]delivery.Sender{
		domain.ChannelInApp: delivery.InApp{},
		domain.ChannelEmail: delivery.Email{Logger: logger},
	}, logger, clock)
	return &fixture{t: t, store: st, matcher: New(st, dispatcher, logger, clock), logs: logs}
}

type syncWriter struct {
	mu sync.Mutex
	w  *bytes.Buffer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}

func (f *fixture) subscribe(user, targetType, targetID string) {
	f.t.Helper()
	if _, _, err := f.store.CreateSubscription(context.Background(), user, targetType, targetID, t0); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) prefs(user string, delays, cancellations, diversions bool, channel string) {
	f.t.Helper()
	if _, err := f.store.SavePreferences(context.Background(), user, domain.Preferences{
		NotifyDelays: delays, NotifyCancellations: cancellations, NotifyDiversions: diversions, Channel: channel}); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) notifications(user string) []domain.Notification {
	f.t.Helper()
	list, err := f.store.ListNotifications(context.Background(), user, 100)
	if err != nil {
		f.t.Fatal(err)
	}
	return list
}

// example loads a contract example; mutate may change its envelope or payload.
func example(t *testing.T, eventType string, mutate func(env map[string]any, payload map[string]any)) consumer.Envelope {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("../../../../contracts/events/examples", eventType+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var env map[string]any
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatal(err)
	}
	if mutate != nil {
		mutate(env, env["payload"].(map[string]any))
	}
	b, _ := json.Marshal(env)
	parsed, err := consumer.ParseEnvelope(b)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func withEventID(id string) func(env, _ map[string]any) {
	return func(env, _ map[string]any) { env["event_id"] = id }
}

// MAT-01, MAT-02, MAT-04: subscribers of the line, a stop, the template and the instance are
// notified once each with their channel; subscribers of other things are not.
func TestDelayNotifiesEachMatchingSubscriberOnce(t *testing.T) {
	f := newFixture(t)
	f.subscribe(alice, domain.TargetLine, lineID)
	f.subscribe(alice, domain.TargetStop, stopID) // matches twice → still once
	f.subscribe(bob, domain.TargetStop, stopID)
	f.subscribe(carol, domain.TargetTripTemplate, tmplID)
	f.subscribe(dave, domain.TargetTripInstance, instID)
	f.subscribe(outsider, domain.TargetLine, otherID)
	f.prefs(bob, true, true, true, domain.ChannelEmail)

	if err := f.matcher.Handle(context.Background(), example(t, "TripDelayed", nil)); err != nil {
		t.Fatal(err)
	}
	for _, user := range []string{alice, bob, carol, dave} {
		list := f.notifications(user)
		if len(list) != 1 {
			t.Fatalf("%s has %d notifications, want 1", user, len(list))
		}
		n := list[0]
		if n.DisruptionID != disrID || n.Title != "Trip delayed" || n.Status != domain.StatusSent ||
			n.DeduplicationKey != user+":"+disrID+":DELAY" || !strings.Contains(n.Message, "10 minutes late") {
			t.Errorf("%s: unexpected notification %+v", user, n)
		}
		wantChannel := domain.ChannelInApp
		if user == bob {
			wantChannel = domain.ChannelEmail
		}
		if n.Channel != wantChannel {
			t.Errorf("%s: channel %s, want %s", user, n.Channel, wantChannel)
		}
	}
	if list := f.notifications(outsider); len(list) != 0 {
		t.Errorf("outsider got %v", list)
	}
	if !strings.Contains(f.logs.String(), `"msg":"email sent (simulated)"`) || !strings.Contains(f.logs.String(), bob) {
		t.Error("bob's email delivery was not logged")
	}
}

// MAT-02, FR19: a passenger who turned the type off gets nothing; defaults mean "on".
func TestPreferencesAreRespected(t *testing.T) {
	f := newFixture(t)
	f.subscribe(alice, domain.TargetLine, lineID) // defaults
	f.subscribe(bob, domain.TargetLine, lineID)
	f.prefs(bob, true, false, true, domain.ChannelInApp) // no cancellations

	if err := f.matcher.Handle(context.Background(), example(t, "TripCancelled", nil)); err != nil {
		t.Fatal(err)
	}
	if len(f.notifications(alice)) != 1 || len(f.notifications(bob)) != 0 {
		t.Errorf("alice=%d bob=%d, want 1 and 0", len(f.notifications(alice)), len(f.notifications(bob)))
	}
}

// Spec 013 decision 2: DisruptionResolved follows the preference of the original type.
func TestResolvedFollowsOriginalTypePreference(t *testing.T) {
	f := newFixture(t)
	f.subscribe(alice, domain.TargetLine, lineID)
	f.subscribe(bob, domain.TargetLine, lineID)
	f.prefs(bob, false, true, true, domain.ChannelInApp) // no delays → no "delay resolved"

	if err := f.matcher.Handle(context.Background(), example(t, "DisruptionResolved", nil)); err != nil {
		t.Fatal(err)
	}
	list := f.notifications(alice)
	if len(list) != 1 || list[0].Title != "Disruption resolved" || !strings.HasSuffix(list[0].DeduplicationKey, ":RESOLVED") {
		t.Errorf("alice: %+v", list)
	}
	if len(f.notifications(bob)) != 0 {
		t.Error("bob muted delays and must not get the delay's resolution")
	}
}

// MAT-03, AM-15: the same event delivered again has no effect.
func TestRedeliveredEventHasNoEffect(t *testing.T) {
	f := newFixture(t)
	f.subscribe(alice, domain.TargetLine, lineID)
	ev := example(t, "TripDelayed", nil)
	for i := 0; i < 3; i++ {
		if err := f.matcher.Handle(context.Background(), ev); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(f.notifications(alice)); n != 1 {
		t.Errorf("%d notifications after 3 deliveries, want 1", n)
	}
	if !strings.Contains(f.logs.String(), "duplicate event ignored") {
		t.Error("duplicate was not logged")
	}
}

// MAT-03, AM-12: another event of the same disruption (e.g. the next trip of a LINE disruption)
// does not notify the same passenger again for the same type.
func TestSameDisruptionDifferentEventNotifiesOnce(t *testing.T) {
	f := newFixture(t)
	f.subscribe(alice, domain.TargetLine, lineID)
	first := example(t, "TripDelayed", nil)
	second := example(t, "TripDelayed", func(env, p map[string]any) {
		env["event_id"] = "aaaaaaaa-1d2f-4a5b-8c6d-7e8f9a0b1c2d"
		p["trip_instance_id"] = otherID
	})
	for _, ev := range []consumer.Envelope{first, second} {
		if err := f.matcher.Handle(context.Background(), ev); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(f.notifications(alice)); n != 1 {
		t.Errorf("%d notifications, want 1", n)
	}
}

// MAT-03, AGENTS.md 4.6: the same event handled concurrently (e.g. two consumers after a
// redelivery) stores one notification per passenger.
func TestConcurrentSameEvent(t *testing.T) {
	f := newFixture(t)
	f.subscribe(alice, domain.TargetLine, lineID)
	f.subscribe(bob, domain.TargetStop, stopID)
	ev := example(t, "TripDiverted", nil)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := f.matcher.Handle(context.Background(), ev); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if a, b := len(f.notifications(alice)), len(f.notifications(bob)); a != 1 || b != 1 {
		t.Errorf("alice=%d bob=%d, want 1 and 1", a, b)
	}
}

// MAT-05: a payload that breaks the contract returns an error (→ DLQ) and stores nothing, not even
// the event id, so a corrected redelivery would still be processed.
func TestInvalidPayloadStoresNothing(t *testing.T) {
	f := newFixture(t)
	f.subscribe(alice, domain.TargetLine, lineID)
	bad := example(t, "TripDelayed", func(_, p map[string]any) { delete(p, "delay_minutes") })
	if err := f.matcher.Handle(context.Background(), bad); err == nil || !consumer.IsPermanent(err) {
		t.Fatalf("expected a permanent error (FT-01), got %v", err)
	}
	if err := f.matcher.Handle(context.Background(), example(t, "TripDelayed", nil)); err != nil {
		t.Fatal(err)
	}
	if n := len(f.notifications(alice)); n != 1 {
		t.Errorf("%d notifications, want 1 (from the valid event only)", n)
	}
}

// Spec 013 decision 3: ticket events are recorded but create no notification (FR9 waits for IN-01).
func TestTicketEventsAreRecordedOnly(t *testing.T) {
	f := newFixture(t)
	f.subscribe(alice, domain.TargetLine, lineID)
	for _, eventType := range []string{"TicketPurchased", "TicketExpired"} {
		ev := example(t, eventType, nil)
		for i := 0; i < 2; i++ {
			if err := f.matcher.Handle(context.Background(), ev); err != nil {
				t.Fatal(err)
			}
		}
	}
	if n := len(f.notifications(alice)); n != 0 {
		t.Errorf("%d notifications from ticket events, want 0", n)
	}
	if strings.Count(f.logs.String(), `"duplicate":true`) != 2 {
		t.Errorf("repeated ticket events should be recognised as duplicates; logs: %s", f.logs.String())
	}
}

// An event that matches nobody is still recorded, so its redelivery is recognised.
func TestEventWithoutSubscribers(t *testing.T) {
	f := newFixture(t)
	ev := example(t, "TripCancelled", withEventID("bbbbbbbb-1d2f-4a5b-8c6d-7e8f9a0b1c2d"))
	for i := 0; i < 2; i++ {
		if err := f.matcher.Handle(context.Background(), ev); err != nil {
			t.Fatal(err)
		}
	}
	if !strings.Contains(f.logs.String(), "duplicate event ignored") {
		t.Error("second delivery should be recognised as a duplicate")
	}
}

// R5 / FR20, AM-12 and AM-15: matching still uses UUIDs and the persisted
// notice distinguishes same-time cancellations, including on broker replay.
func TestCancellationLineCodeDeliveryAndLegacyReplay(t *testing.T) {
	f := newFixture(t)
	f.subscribe(alice, domain.TargetLine, lineID)
	f.subscribe(alice, domain.TargetLine, otherID)
	f.subscribe(alice, domain.TargetStop, stopID)
	l2 := example(t, "TripCancelled", nil)
	l3 := example(t, "TripCancelled", func(env, payload map[string]any) {
		env["event_id"] = "aaaaaaaa-1d2f-4a5b-8c6d-7e8f9a0b1c2d"
		payload["line_id"], payload["line_code"], payload["disruption_id"] = otherID, "L3", otherID
		delete(payload, "description")
	})
	legacy := example(t, "TripCancelled", func(env, payload map[string]any) {
		env["event_id"] = "bbbbbbbb-1d2f-4a5b-8c6d-7e8f9a0b1c2d"
		payload["disruption_id"] = instID
		delete(payload, "line_code")
		delete(payload, "description")
	})
	sameDisruption := example(t, "TripCancelled", withEventID("cccccccc-1d2f-4a5b-8c6d-7e8f9a0b1c2d"))
	for _, env := range []consumer.Envelope{l2, l3, legacy, l2, l3, legacy, sameDisruption} {
		if err := f.matcher.Handle(context.Background(), env); err != nil {
			t.Fatal(err)
		}
	}

	want := map[string]string{
		disrID:  "The 08:30 trip on line L2 on 2026-12-11 has been cancelled. Road closure in the Baixa.",
		otherID: "The 08:30 trip on line L3 on 2026-12-11 has been cancelled.",
		instID:  "The 08:30 trip on 2026-12-11 has been cancelled.",
	}
	list := f.notifications(alice)
	if len(list) != len(want) {
		t.Fatalf("got %d notifications, want %d", len(list), len(want))
	}
	for _, n := range list {
		if n.Title != "Trip cancelled" || n.Message != want[n.DisruptionID] || n.Status != domain.StatusSent ||
			n.DeduplicationKey != domain.DeduplicationKey(alice, n.DisruptionID, domain.NotificationCancellation) {
			t.Errorf("unexpected delivered notification: %+v", n)
		}
		delete(want, n.DisruptionID)
	}
}
