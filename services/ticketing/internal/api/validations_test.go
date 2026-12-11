package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/coreclient"
)

// fakeTrips answers TripExists with err for every trip; onCall runs while "Core" is answering.
type fakeTrips struct {
	err    error
	calls  int
	onCall func()
}

func (f *fakeTrips) TripExists(context.Context, string) error {
	f.calls++
	if f.onCall != nil {
		f.onCall()
	}
	return f.err
}

func staff(t *testing.T) string {
	return token(t, "staff-1", RoleStaff, testSecret, testNow.Add(time.Hour), jwt.SigningMethodHS256)
}

func newValidationEnv(t *testing.T) (*testEnv, *fakeTrips, string) {
	t.Helper()
	e := newEnv(t)
	trips := &fakeTrips{}
	e.router = NewRouter(e.store, Config{JWTSecret: testSecret, Now: func() time.Time { return e.now }, Trips: trips,
		Logger: slog.New(slog.NewJSONHandler(io.Discard, nil))})
	w := e.do("POST", "/api/tickets", passenger(t, "user-a"), "buy", buyBody("T2"))
	var tk map[string]any
	json.Unmarshal(w.Body.Bytes(), &tk)
	return e, trips, tk["id"].(string)
}

func validationBody(ticketID, trip string) string {
	return `{"ticket_id":"` + ticketID + `","trip_instance_id":"` + trip + `","stop_id":"stop-1"}`
}

func countValidations(t *testing.T, e *testEnv, ticketID string) int {
	t.Helper()
	list, err := e.store.ListValidations(context.Background(), ticketID, "")
	if err != nil {
		t.Fatal(err)
	}
	return len(list)
}

func TestValidationRequiresStaff(t *testing.T) {
	e, _, id := newValidationEnv(t)
	if w := e.do("POST", "/api/validations", passenger(t, "user-a"), "k", validationBody(id, "trip-1")); w.Code != 403 {
		t.Fatalf("passenger: want 403, got %d", w.Code)
	}
	if w := e.do("GET", "/api/validations?ticket_id="+id, "", "", ""); w.Code != 401 {
		t.Fatalf("anonymous: want 401, got %d", w.Code)
	}
}

func TestValidationHistoryRequiresStaff(t *testing.T) {
	e, _, id := newValidationEnv(t)
	expired := token(t, "staff-1", RoleStaff, testSecret, testNow.Add(-time.Minute), jwt.SigningMethodHS256)

	for _, tt := range []struct {
		name  string
		token string
		want  int
	}{
		{"staff", staff(t), 200},
		{"passenger", passenger(t, "user-a"), 403},
		{"missing", "", 401},
		{"expired staff", expired, 401},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := e.do("GET", "/api/validations?ticket_id="+id, tt.token, "", "")
			if w.Code != tt.want {
				t.Fatalf("want %d, got %d: %s", tt.want, w.Code, w.Body)
			}
		})
	}
}

func TestValidationHTTPFlow(t *testing.T) {
	e, _, id := newValidationEnv(t)
	tok := staff(t)
	if w := e.do("POST", "/api/validations", tok, "", validationBody(id, "trip-1")); w.Code != 400 {
		t.Fatalf("missing key: want 400, got %d", w.Code)
	}
	if w := e.do("POST", "/api/validations", tok, "k", `{"ticket_id":"`+id+`"}`); w.Code != 400 {
		t.Fatalf("missing trip: want 400, got %d", w.Code)
	}
	first := e.do("POST", "/api/validations", tok, "k1", validationBody(id, "trip-1"))
	if first.Code != 201 {
		t.Fatalf("first: %d %s", first.Code, first.Body)
	}
	var v map[string]any
	json.Unmarshal(first.Body.Bytes(), &v)
	if v["status"] != "ACCEPTED" || v["remaining_journeys"] != float64(9) || v["stop_id"] != "stop-1" || v["reason"] != nil || v["trip_full"] != false {
		t.Fatalf("unexpected %s", first.Body)
	}
	if w := e.do("POST", "/api/validations", tok, "k1", validationBody(id, "trip-1")); w.Code != 200 || w.Body.String() != first.Body.String() {
		t.Fatalf("replay: %d %s", w.Code, w.Body)
	}
	if w := e.do("POST", "/api/validations", tok, "k1", validationBody(id, "trip-2")); w.Code != 409 {
		t.Fatalf("conflict: want 409, got %d", w.Code)
	}
	dup := e.do("POST", "/api/validations", tok, "k2", validationBody(id, "trip-1"))
	json.Unmarshal(dup.Body.Bytes(), &v)
	if dup.Code != 201 || v["status"] != "DUPLICATE" || v["remaining_journeys"] != float64(9) {
		t.Fatalf("duplicate: %d %s", dup.Code, dup.Body)
	}
	if w := e.do("POST", "/api/validations", tok, "k3", validationBody("missing", "trip-1")); w.Code != 404 {
		t.Fatalf("unknown ticket: want 404, got %d", w.Code)
	}
	list := e.do("GET", "/api/validations?ticket_id="+id, tok, "", "")
	var rows []map[string]any
	json.Unmarshal(list.Body.Bytes(), &rows)
	if list.Code != 200 || len(rows) != 2 {
		t.Fatalf("list: %d %s", list.Code, list.Body)
	}
	if w := e.do("GET", "/api/validations", tok, "", ""); w.Code != 400 {
		t.Fatalf("list without filter: want 400, got %d", w.Code)
	}
}

func TestValidationRejectedExpiredHasReason(t *testing.T) {
	e, _, _ := newValidationEnv(t)
	w := e.do("POST", "/api/tickets", passenger(t, "user-a"), "buy-daily", buyBody("T3"))
	var tk map[string]any
	json.Unmarshal(w.Body.Bytes(), &tk)
	e.now = testNow.Add(25 * time.Hour)
	tok := token(t, "staff-1", RoleStaff, testSecret, e.now.Add(time.Hour), jwt.SigningMethodHS256)
	w = e.do("POST", "/api/validations", tok, "late", validationBody(tk["id"].(string), "trip-1"))
	var v map[string]any
	json.Unmarshal(w.Body.Bytes(), &v)
	if w.Code != 201 || v["status"] != "REJECTED" || v["reason"] != "EXPIRED" {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

// TV-07: Core answers 404 -> 422; Core down -> 503 unless the trip was confirmed before.
func TestValidationCoreFailures(t *testing.T) {
	e, trips, id := newValidationEnv(t)
	tok := staff(t)

	trips.err = coreclient.ErrTripNotFound
	if w := e.do("POST", "/api/validations", tok, "a", validationBody(id, "ghost-trip")); w.Code != 422 {
		t.Fatalf("core 404: want 422, got %d", w.Code)
	}

	trips.err = coreclient.ErrUnavailable
	if w := e.do("POST", "/api/validations", tok, "b", validationBody(id, "trip-1")); w.Code != 503 {
		t.Fatalf("core down, unknown trip: want 503, got %d", w.Code)
	}
	if n := countValidations(t, e, id); n != 0 {
		t.Fatalf("errors stored %d rows", n)
	}

	trips.err = nil // Core confirms trip-1 once
	if w := e.do("POST", "/api/validations", tok, "c", validationBody(id, "trip-1")); w.Code != 201 {
		t.Fatalf("core up: %d", w.Code)
	}
	trips.err = coreclient.ErrUnavailable
	w := e.do("POST", "/api/validations", tok, "d", validationBody(id, "trip-1"))
	var v map[string]any
	json.Unmarshal(w.Body.Bytes(), &v)
	if w.Code != 201 || v["status"] != "DUPLICATE" {
		t.Fatalf("core down, cached trip: want 201 DUPLICATE, got %d %s", w.Code, w.Body)
	}
	if known, _ := e.store.IsTripKnown(context.Background(), "trip-1"); !known {
		t.Fatal("trip-1 not cached")
	}
}

// TV-03 (PR #51 review): a known key is answered before Core is asked. A replay keeps its
// original 200 even when Core now says 404 or is down, and the same key with another (unknown)
// trip is a 409, not a 422.
func TestValidationKeyCheckedBeforeCore(t *testing.T) {
	e, trips, id := newValidationEnv(t)
	tok := staff(t)
	first := e.do("POST", "/api/validations", tok, "k1", validationBody(id, "trip-1"))
	if first.Code != 201 {
		t.Fatalf("first: %d %s", first.Code, first.Body)
	}
	calls := trips.calls
	for _, coreErr := range []error{coreclient.ErrTripNotFound, coreclient.ErrUnavailable} {
		trips.err = coreErr
		if w := e.do("POST", "/api/validations", tok, "k1", validationBody(id, "trip-1")); w.Code != 200 || w.Body.String() != first.Body.String() {
			t.Fatalf("replay with core error %v: %d %s", coreErr, w.Code, w.Body)
		}
		if w := e.do("POST", "/api/validations", tok, "k1", validationBody(id, "ghost-trip")); w.Code != 409 {
			t.Fatalf("same key, unknown trip, core error %v: want 409, got %d %s", coreErr, w.Code, w.Body)
		}
	}
	if trips.calls != calls {
		t.Fatalf("Core was asked %d more times for known keys", trips.calls-calls)
	}
	if n := countValidations(t, e, id); n != 1 {
		t.Fatalf("want 1 row, got %d", n)
	}
}

// TV-03 (PR #51 review): the replay returns the original response, not the ticket's state now.
func TestValidationReplayKeepsOriginalRemainingJourneys(t *testing.T) {
	e, _, id := newValidationEnv(t)
	tok := staff(t)
	a := e.do("POST", "/api/validations", tok, "ka", validationBody(id, "trip-a"))
	b := e.do("POST", "/api/validations", tok, "kb", validationBody(id, "trip-b"))
	var va, vb map[string]any
	json.Unmarshal(a.Body.Bytes(), &va)
	json.Unmarshal(b.Body.Bytes(), &vb)
	if va["remaining_journeys"] != float64(9) || vb["remaining_journeys"] != float64(8) {
		t.Fatalf("a=%s b=%s", a.Body, b.Body)
	}
	if w := e.do("POST", "/api/validations", tok, "ka", validationBody(id, "trip-a")); w.Code != 200 || w.Body.String() != a.Body.String() {
		t.Fatalf("replay of A: want 200 %s, got %d %s", a.Body, w.Code, w.Body)
	}
}

// D25 (PR #51 review): validity is checked at decision time, after Core answers. A ticket that
// expires while Core is being asked is rejected, and validation_timestamp is the decision time.
func TestValidationUsesDecisionTime(t *testing.T) {
	e, trips, _ := newValidationEnv(t)
	w := e.do("POST", "/api/tickets", passenger(t, "user-a"), "buy-daily", buyBody("T3")) // valid 24 h
	var tk map[string]any
	json.Unmarshal(w.Body.Bytes(), &tk)
	e.now = testNow.Add(24*time.Hour - time.Second) // request arrives 1 s before valid_until
	tok := token(t, "staff-1", RoleStaff, testSecret, e.now.Add(time.Hour), jwt.SigningMethodHS256)
	decided := testNow.Add(24*time.Hour + time.Second)
	trips.onCall = func() { e.now = decided } // Core answers 2 s later
	w = e.do("POST", "/api/validations", tok, "edge", validationBody(tk["id"].(string), "trip-1"))
	var v map[string]any
	json.Unmarshal(w.Body.Bytes(), &v)
	if w.Code != 201 || v["status"] != "REJECTED" || v["reason"] != "EXPIRED" ||
		v["validation_timestamp"] != decided.Format(time.RFC3339) {
		t.Fatalf("want REJECTED/EXPIRED at %s, got %d %s", decided.Format(time.RFC3339), w.Code, w.Body)
	}
}
