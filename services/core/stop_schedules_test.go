package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jlduni/projectmetroasd/services/core/internal/domain"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
	"github.com/jlduni/projectmetroasd/services/core/migrations"
)

func TestTripStopSchedulesEndpointAfterNetworkUpgrade(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy-core.db")
	createLegacyScheduleFixture(t, path)
	network, err := store.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { network.Close() })

	gin.SetMode(gin.TestMode)
	router, err := newRouter(network)
	if err != nil {
		t.Fatal(err)
	}
	get := func(url string, status int, result any) {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
		if w.Code != status || w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
			t.Fatalf("GET %s: got %d %s, want JSON %d", url, w.Code, w.Body, status)
		}
		if err := json.Unmarshal(w.Body.Bytes(), result); err != nil {
			t.Fatal(err)
		}
	}

	var trip struct {
		ID string `json:"id"`
	}
	get("/api/trips/fixture-trip", http.StatusOK, &trip)
	if trip.ID != "fixture-trip" {
		t.Fatalf("existing Ticketing lookup changed: %v", trip)
	}
	const schedulesPath = "/api/trips/fixture-trip/stop-schedules"
	var empty store.TripStopSchedules
	get(schedulesPath, http.StatusOK, &empty)
	if empty.TripInstanceID != "fixture-trip" || empty.Stops == nil || len(empty.Stops) != 0 {
		t.Fatalf("wanted an existing trip with an empty list: %+v", empty)
	}
	var missing map[string]string
	get("/api/trips/missing/stop-schedules", http.StatusNotFound, &missing)
	if missing["error"] != "not_found" {
		t.Fatalf("expected the standard not_found response: %v", missing)
	}

	addScheduleFixture(t, path)
	var before store.TripStopSchedules
	get(schedulesPath, http.StatusOK, &before)
	if len(before.Stops) != 4 || before.Stops[2].SequenceOrder != 3 ||
		before.Stops[2].EstimatedArrival != "2026-12-04T08:20:00Z" {
		t.Fatalf("unexpected original schedule: %+v", before)
	}
	var beforeTracking domain.ProjectedTrip
	get("/api/trips/fixture-trip", http.StatusOK, &beforeTracking)
	if beforeTracking.Status != domain.TripStatusOnTime || len(beforeTracking.Stops) != 4 {
		t.Fatalf("unexpected tracking before delay: %+v", beforeTracking)
	}
	if err := network.ApplyTripDelay(ctx, "fixture-trip", "occurrence-3", 6); err != nil {
		t.Fatal(err)
	}

	var delayed store.TripStopSchedules
	get(schedulesPath, http.StatusOK, &delayed)
	if delayed.Status != "DELAYED" || delayed.DelayMinutes != 6 || len(delayed.Stops) != 4 ||
		delayed.Stops[0] != before.Stops[0] || delayed.Stops[1] != before.Stops[1] ||
		delayed.Stops[2].EstimatedArrival != "2026-12-04T08:26:00Z" ||
		delayed.Stops[3].EstimatedArrival != "2026-12-04T08:36:00Z" ||
		delayed.Stops[2].ScheduledArrival != before.Stops[2].ScheduledArrival ||
		delayed.Stops[3].ScheduledArrival != before.Stops[3].ScheduledArrival {
		t.Fatalf("unexpected recalculated schedule: %+v", delayed)
	}
	for _, stop := range delayed.Stops {
		t.Logf("%d: planned %s, estimated %s", stop.SequenceOrder, stop.ScheduledArrival, stop.EstimatedArrival)
	}
	var afterTracking domain.ProjectedTrip
	get("/api/trips/fixture-trip", http.StatusOK, &afterTracking)
	if afterTracking.Status != domain.TripStatusDelayed || len(afterTracking.Stops) != 4 ||
		afterTracking.Disruption == nil || afterTracking.Disruption.DelayMinutes == nil ||
		*afterTracking.Disruption.DelayMinutes != 6 {
		t.Fatalf("unexpected tracking after delay: %+v", afterTracking)
	}
	for i, stop := range afterTracking.Stops {
		if stop.EstimatedArrivalUTC == nil ||
			stop.EstimatedArrivalUTC.Format(time.RFC3339) != delayed.Stops[i].EstimatedArrival ||
			!stop.ScheduledArrivalUTC.Equal(beforeTracking.Stops[i].ScheduledArrivalUTC) {
			t.Fatalf("tracking occurrence %d differs from persisted schedules: %+v", i+1, stop)
		}
		want := domain.StopStatusOnTime
		if i >= 2 {
			want = domain.StopStatusDelayed
		}
		if stop.StopStatus != want {
			t.Fatalf("occurrence %d tracking status = %s, want %s", i+1, stop.StopStatus, want)
		}
	}
}

func createLegacyScheduleFixture(t *testing.T, path string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	schema, err := migrations.Files.ReadFile("0001_network.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`PRAGMA foreign_keys = ON;
        CREATE TABLE schema_migrations (
            version TEXT NOT NULL PRIMARY KEY,
            applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
        );
        INSERT INTO schema_migrations (version) VALUES ('0001_network.sql');
        INSERT INTO lines VALUES ('line', 'L1', 'Fixture line', '#000000', 1);
        INSERT INTO stops (id, code, name, zone) VALUES ('stop', 'T1', 'Fixture stop', 'A');
        INSERT INTO day_types VALUES ('weekday', 'WEEKDAY', 'Fixture weekday');
        INSERT INTO trip_templates (id,line_id,day_type_id,departure_time,direction,max_capacity) VALUES ('template', 'line', 'weekday', '08:00', 'OUTBOUND', 80);
        INSERT INTO trip_instances (id, trip_template_id, date) VALUES ('fixture-trip', 'template', '2026-12-04');`); err != nil {
		t.Fatal(err)
	}
}

func addScheduleFixture(t *testing.T, path string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	start := time.Date(2026, 12, 4, 8, 0, 0, 0, time.UTC)
	for index, id := range []string{"occurrence-1", "occurrence-2", "occurrence-3", "occurrence-4"} {
		arrival := start.Add(time.Duration(index) * 10 * time.Minute).Format(time.RFC3339)
		if _, err := db.Exec(`INSERT INTO stop_schedules
            (id, trip_instance_id, stop_id, sequence_order, scheduled_arrival, scheduled_departure, estimated_arrival)
            VALUES (?, 'fixture-trip', 'stop', ?, ?, ?, ?)`, id, index+1, arrival, arrival, arrival); err != nil {
			t.Fatal(err)
		}
	}
}
