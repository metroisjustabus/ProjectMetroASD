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
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

func TestStopTimetableEndpoint(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "core.db")
	createLegacyScheduleFixture(t, path)
	network, err := store.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = network.Close() })
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO stops (id, code, name, zone) VALUES ('other-stop', 'T2', 'Other stop', 'A');
        INSERT INTO trip_instances (id, trip_template_id, date) VALUES ('next-trip', 'template', '2026-12-05');
        INSERT INTO stop_schedules
          (id, trip_instance_id, stop_id, sequence_order, scheduled_arrival, scheduled_departure, estimated_arrival)
        VALUES
          ('night', 'fixture-trip', 'stop', 3, '2026-12-05T00:01:00Z', '2026-12-05T00:02:00Z', '2026-12-05T00:03:00Z'),
          ('tied-b', 'fixture-trip', 'stop', 2, '2026-12-04T08:03:00Z', '2026-12-04T08:05:00Z', '2026-12-04T08:03:00Z'),
          ('tied-a', 'fixture-trip', 'stop', 1, '2026-12-04T08:04:00Z', '2026-12-04T08:05:00Z', '2026-12-04T08:04:00Z'),
          ('other-stop', 'fixture-trip', 'other-stop', 4, '2026-12-04T08:01:00Z', '2026-12-04T08:02:00Z', '2026-12-04T08:01:00Z'),
          ('next', 'next-trip', 'stop', 1, '2026-12-05T08:00:00Z', '2026-12-05T08:01:00Z', '2026-12-05T08:00:00Z');`); err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	router, err := newRouter(network)
	if err != nil {
		t.Fatal(err)
	}
	const route = "/api/stops/stop/schedules"
	var timetable store.StopTimetable
	readTimetableResponse(t, router, route+"?date=2026-12-04", http.StatusOK, &timetable)
	if timetable.StopID != "stop" || timetable.ServiceDate != "2026-12-04" || timetable.IsDemo ||
		timetable.AvailableDates == nil || len(timetable.Schedules) != 3 {
		t.Fatalf("unexpected timetable: %+v", timetable)
	}
	if timetable.Schedules[0].ID != "tied-a" || timetable.Schedules[1].ID != "tied-b" {
		t.Fatalf("departure ties should be sorted by occurrence ID: %+v", timetable.Schedules)
	}
	if night := timetable.Schedules[2]; night.ID != "night" || night.LineCode != "L1" || night.Direction != "OUTBOUND" ||
		night.ScheduledArrival != "2026-12-05T00:01:00Z" || night.ScheduledDeparture != "2026-12-05T00:02:00Z" {
		t.Fatalf("expected the planned times of the same service day: %+v", night)
	}
	readTimetableResponse(t, router, route+"?date=2026-12-05", http.StatusOK, &timetable)
	if len(timetable.Schedules) != 1 || timetable.Schedules[0].ID != "next" {
		t.Fatalf("timelines of different service dates were mixed: %+v", timetable)
	}
	readTimetableResponse(t, router, route+"?date=2026-12-06", http.StatusOK, &timetable)
	if timetable.Schedules == nil || len(timetable.Schedules) != 0 {
		t.Fatalf("expected an empty schedules array: %+v", timetable)
	}
	// Only boardings earlier than the destination occurrence on the same dated trip qualify (FR5).
	filter := "?date=2026-12-04&destination_stop_id=other-stop"
	readTimetableResponse(t, router, route+filter, http.StatusOK, &timetable)
	if len(timetable.Schedules) != 3 || timetable.Schedules[0].TripInstanceID != "fixture-trip" ||
		timetable.Schedules[2].ScheduledDeparture != "2026-12-05T00:02:00Z" {
		t.Fatalf("unexpected direct departures: %+v", timetable)
	}
	readTimetableResponse(t, router, "/api/stops/other-stop/schedules?date=2026-12-04&destination_stop_id=stop",
		http.StatusOK, &timetable)
	if len(timetable.Schedules) != 0 {
		t.Fatalf("included a destination that precedes the origin: %+v", timetable)
	}
	readTimetableResponse(t, router, route+"?date=2026-12-05&destination_stop_id=other-stop", http.StatusOK, &timetable)
	if len(timetable.Schedules) != 0 {
		t.Fatalf("matched a destination from a different trip: %+v", timetable)
	}

	var response map[string]string
	readTimetableResponse(t, router, route+"?date=2026-02-30", http.StatusBadRequest, &response)
	if response["error"] != "invalid_date" {
		t.Fatalf("expected invalid_date: %v", response)
	}
	readTimetableResponse(t, router, route+"?date=2026-12-04&destination_stop_id=stop", http.StatusBadRequest, &response)
	if response["error"] != "invalid_destination" {
		t.Fatalf("expected invalid_destination: %v", response)
	}
	readTimetableResponse(t, router, route+"?date=2026-12-04&destination_stop_id=missing", http.StatusNotFound, &response)
	readTimetableResponse(t, router, "/api/stops/missing/schedules?date=2026-12-06", http.StatusNotFound, &response)
	if response["error"] != "not_found" {
		t.Fatalf("expected not_found: %v", response)
	}
}

func TestDemoTimetableFollowsServiceCalendar(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	network, cleanup, err := store.OpenDemoTimetable(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	stops, err := network.Stops(ctx)
	if err != nil || len(stops) == 0 || stops[0].Code != "STOP_01" {
		t.Fatalf("expected Coimbra-B as STOP_01: %v %v", stops, err)
	}
	for _, day := range []struct {
		date, firstDeparture string
		count                int
	}{
		{"2026-12-07", "2026-12-07T06:30:00Z", 33},
		{"2026-12-08", "2026-12-08T08:00:00Z", 14},
	} {
		schedule, err := network.Timetable(ctx, stops[0].ID, day.date, "", now)
		if err != nil {
			t.Fatal(err)
		}
		if !schedule.IsDemo || len(schedule.AvailableDates) != 8 || schedule.AvailableDates[0] != "2026-12-07" ||
			schedule.AvailableDates[7] != "2026-12-14" || len(schedule.Schedules) != day.count ||
			schedule.Schedules[0].ScheduledDeparture != day.firstDeparture {
			t.Fatalf("unexpected demo timetable for %s: %+v", day.date, schedule)
		}
	}
}

func readTimetableResponse(t *testing.T, router http.Handler, path string, status int, result any) {
	t.Helper()
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	if response.Code != status {
		t.Fatalf("GET %s returned %d, want %d: %s", path, response.Code, status, response.Body)
	}
	if err := json.Unmarshal(response.Body.Bytes(), result); err != nil {
		t.Fatal(err)
	}
}
