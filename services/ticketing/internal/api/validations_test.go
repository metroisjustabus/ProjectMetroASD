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

// fakeTrips answers TripExists with err for every trip.
type fakeTrips struct{ err error }

func (f *fakeTrips) TripExists(context.Context, string) error { return f.err }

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
