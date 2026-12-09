package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jlduni/projectmetroasd/services/core/internal/domain"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

func testNetworkRouter(t *testing.T, seed bool) (*gin.Engine, *store.Store) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	network, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "core.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { network.Close() })
	if seed {
		date := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
		if err := network.SeedNetwork(context.Background(), date); err != nil {
			t.Fatal(err)
		}
	}
	router, err := NewRouter(store.NewSQLiteTripReader(network), discardLogger())
	if err != nil {
		t.Fatal(err)
	}
	RegisterNetwork(router.Group("/api"), network)
	return router, network
}

func get(t *testing.T, router *gin.Engine, path string, status int) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	if w.Code != status || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("GET %s: wanted JSON %d, got %d %s", path, status, w.Code, w.Body)
	}
	return w
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var result T
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestTripLookup(t *testing.T) {
	router, network := testNetworkRouter(t, true)
	trips, err := network.Trips(context.Background(), "2026-12-04", "")
	if err != nil || len(trips) == 0 {
		t.Fatalf("load seeded trips: %v", err)
	}

	tripID := trips[0].ID
	found := decode[domain.ProjectedTrip](t, get(t, router, "/api/trips/"+tripID, http.StatusOK))
	if found.TripInstanceID != tripID || found.Stops == nil || len(found.Stops) != 0 {
		t.Fatalf("trip reply: %+v", found)
	}
	missing := decode[map[string]string](t, get(t, router, "/api/trips/missing", http.StatusNotFound))
	if missing["error"] != "trip instance not found" {
		t.Fatalf("missing trip reply: %+v", missing)
	}
	if err := network.Close(); err != nil {
		t.Fatal(err)
	}
	failed := decode[map[string]string](t, get(t, router, "/api/trips/"+tripID, http.StatusInternalServerError))
	if failed["error"] != "failed to retrieve trip instance" {
		t.Fatalf("failed trip reply: %+v", failed)
	}
}

func TestDemoTripRequiresPersistedInstance(t *testing.T) {
	router, _ := testNetworkRouter(t, false)
	get(t, router, "/api/trips/4ea49409-ffbb-5ba8-a1e5-8473809e35ee", http.StatusNotFound)
}

func TestLinesAndStops(t *testing.T) {
	router, _ := testNetworkRouter(t, true)
	lines := decode[[]store.Line](t, get(t, router, "/api/lines", http.StatusOK))
	if len(lines) != 4 || lines[0].Code != "L1" || lines[3].Code != "L4" || lines[3].IsActive {
		t.Fatalf("lines: %+v", lines)
	}
	stops := decode[[]store.Stop](t, get(t, router, "/api/stops", http.StatusOK))
	if len(stops) != 42 || stops[0].Code != "STOP_01" || stops[0].Latitude != nil {
		t.Fatalf("stops: %+v", stops)
	}
	lineStops := decode[[]store.LineStop](t, get(t, router, "/api/lines/"+lines[1].ID+"/stops", http.StatusOK))
	if len(lineStops) != 32 || lineStops[0].Name != "República" || lineStops[1].Name != "Mercado" {
		t.Fatalf("line stops: %+v", lineStops)
	}
	for i, stop := range lineStops {
		if stop.SequenceOrder != i+1 {
			t.Fatalf("unexpected sequence: %+v", stop)
		}
	}
	stop := decode[store.StopDetails](t, get(t, router, "/api/stops/"+stops[0].ID, http.StatusOK))
	if stop.ID != stops[0].ID || len(stop.Lines) != 2 || stop.Lines[0].Code != "L1" || stop.Lines[1].Code != "L3" {
		t.Fatalf("stop details: %+v", stop)
	}
	get(t, router, "/api/lines/missing/stops", http.StatusNotFound)
	get(t, router, "/api/stops/missing", http.StatusNotFound)
}

func TestTripFilters(t *testing.T) {
	router, _ := testNetworkRouter(t, true)
	lines := decode[[]store.Line](t, get(t, router, "/api/lines", http.StatusOK))
	const date = "2026-12-04"
	all := decode[[]store.TripInstance](t, get(t, router, "/api/trips?date="+date, http.StatusOK))
	if len(all) != 236 {
		t.Fatalf("all weekday trips: %d", len(all))
	}
	filtered := decode[[]map[string]string](t, get(t, router, "/api/trips?date="+date+"&line_id="+lines[0].ID, http.StatusOK))
	if len(filtered) != 66 {
		t.Fatalf("weekday L1 trips: %d", len(filtered))
	}
	for i, trip := range filtered {
		if trip["line_id"] != lines[0].ID || trip["date"] != date || trip["status"] != "NORMAL" {
			t.Fatalf("unexpected trip: %+v", trip)
		}
		if trip["trip_template_id"] == "" {
			t.Fatalf("trip %s is missing its template ID", trip["id"])
		}
		if _, err := time.Parse(time.TimeOnly, trip["departure_time"]); err != nil {
			t.Fatalf("trip %s has an invalid departure time: %v", trip["id"], err)
		}
		if i > 0 && filtered[i-1]["departure_time"] > trip["departure_time"] {
			t.Fatalf("trip %s is out of departure order: %+v", trip["id"], trip)
		}
	}
	first, next := filtered[0], filtered[2]
	if first["departure_time"] != "06:30:00" || next["departure_time"] != "07:00:00" || first["trip_template_id"] == next["trip_template_id"] {
		t.Fatalf("unexpected first weekday L1 departures: %+v and %+v", first, next)
	}
	// AM-02: the next weekday has its own instance, backed by the same recurring trip.
	monday := decode[[]map[string]string](t, get(t, router, "/api/trips?date=2026-12-07&line_id="+lines[0].ID, http.StatusOK))
	foundRecurring := false
	for _, trip := range monday {
		if trip["trip_template_id"] == first["trip_template_id"] {
			foundRecurring = true
			if trip["id"] == first["id"] || trip["departure_time"] != first["departure_time"] {
				t.Fatalf("unexpected Monday instance of recurring trip: %+v", trip)
			}
			break
		}
	}
	if !foundRecurring {
		t.Fatalf("no Monday instance for template %s", first["trip_template_id"])
	}
	// An hourly L1 schedule from 07:00 through 22:00 has 16 departures per direction.
	saturday := decode[[]store.TripInstance](t, get(t, router, "/api/trips?date=2026-12-05&line_id="+lines[0].ID, http.StatusOK))
	if len(saturday) != 32 {
		t.Fatalf("Saturday L1 trips: %d", len(saturday))
	}
	holiday := decode[[]store.TripInstance](t, get(t, router, "/api/trips?date=2026-12-08", http.StatusOK))
	if len(holiday) != 100 {
		t.Fatalf("holiday trips: %d", len(holiday))
	}

	for _, path := range []string{"/api/trips", "/api/trips?date=2026-2-04", "/api/trips?date=2026-02-31", "/api/trips?date=" + date + "&line_id="} {
		get(t, router, path, http.StatusBadRequest)
	}
	for _, path := range []string{"/api/trips?date=2026-12-20", "/api/trips?date=" + date + "&line_id=unknown"} {
		if body := get(t, router, path, http.StatusOK).Body.String(); body != "[]" {
			t.Fatalf("GET %s: want [], got %s", path, body)
		}
	}
}

func TestEmptyNetworkLists(t *testing.T) {
	router, _ := testNetworkRouter(t, false)
	for _, path := range []string{"/api/lines", "/api/stops", "/api/trips?date=2026-12-04"} {
		if body := get(t, router, path, http.StatusOK).Body.String(); body != "[]" {
			t.Fatalf("GET %s: want [], got %s", path, body)
		}
	}
}
