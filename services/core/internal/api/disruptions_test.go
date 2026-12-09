package api

import (
	"context"
	"database/sql"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/jlduni/projectmetroasd/services/core/internal/domain"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

func TestStaffDisruptionLifecycleAndPublicSchedule(t *testing.T) {
	f := setupAuth(t, "")
	RegisterNetwork(f.router.Group("/api"), f.db)
	handler, err := NewTripHandler(store.NewSQLiteTripReader(f.db), slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	f.router.GET("/api/trips/:trip_instance_id", handler.GetTripByID)
	tripID := seedDisruptionTrip(t, f)
	base := "/api/trips/" + tripID
	create := store.DisruptionInput{
		Type: "CANCELLATION", FirstStopScheduleID: "occurrence-3", Description: "Road closed",
	}
	f.request(t, "POST", base+"/disruptions", create, nil, http.StatusUnauthorized)
	f.request(t, "POST", "/api/auth/signup", authFields(testBuyer, testPassword), csrfHeaders(f.token(t)), http.StatusOK)
	f.login(t, testBuyer)
	f.request(t, "POST", base+"/disruptions", create, csrfHeaders(f.token(t)), http.StatusForbidden)
	f.cookie = nil
	f.login(t, testStaff)
	headers := csrfHeaders(f.token(t))
	f.request(t, "POST", base+"/disruptions", create, map[string]string{"Origin": testOrigin}, http.StatusForbidden)
	untouched := decode[store.DisruptionHistory](t, f.request(t, "GET", base+"/disruptions", nil, nil, http.StatusOK))
	if untouched.Disruptions == nil || len(untouched.Disruptions) != 0 {
		t.Fatalf("rejected requests changed history: %+v", untouched)
	}

	if err := f.db.ApplyTripDelay(context.Background(), tripID, "occurrence-3", 6); err != nil {
		t.Fatal(err)
	}
	change := decode[store.DisruptionChange](t,
		f.request(t, "POST", base+"/disruptions", create, headers, http.StatusCreated))
	if change.TripStatus != "CANCELLED" || change.DelayMinutes != 6 || change.Disruption.Status != "ACTIVE" {
		t.Fatalf("cancelled trip: %+v", change)
	}
	f.request(t, "POST", base+"/disruptions", create, headers, http.StatusConflict)
	cancelled := decode[store.TripStopSchedules](t, f.request(t, "GET", base+"/stop-schedules", nil, nil, http.StatusOK))
	if len(cancelled.Stops) != 4 || cancelled.Stops[0].ServiceEffect != "" || cancelled.Stops[1].ServiceEffect != "" ||
		cancelled.Stops[2].ServiceEffect != "CANCELLED" || cancelled.Stops[3].ServiceEffect != "CANCELLED" ||
		cancelled.Stops[2].ScheduledArrival != "2026-12-05T08:20:00Z" {
		t.Fatalf("unexpected effects: %+v", cancelled)
	}
	projected := decode[domain.ProjectedTrip](t, f.request(t, "GET", base, nil, nil, http.StatusOK))
	if projected.Status != domain.TripStatusCancelled || len(projected.Stops) != 4 ||
		projected.Stops[1].StopStatus != domain.StopStatusOnTime ||
		projected.Stops[2].StopStatus != domain.StopStatusCancelled || projected.Stops[2].EstimatedArrivalUTC != nil ||
		projected.Disruption == nil || projected.Disruption.Message != "Road closed" {
		t.Fatalf("unexpected cancelled trip projection: %+v", projected)
	}
	item := "/api/disruptions/" + change.Disruption.ID
	resume := map[string]any{"first_stop_schedule_id": "occurrence-3", "delay_minutes": 6}
	f.request(t, "POST", item+"/resume", resume, headers, http.StatusConflict)
	f.clock = f.clock.Add(time.Minute)
	resolution := decode[store.DisruptionChange](t, f.request(t, "POST", item+"/resolve",
		map[string]string{"outcome": "AWAITING_RESUME"}, headers, http.StatusOK))
	if resolution.Disruption.Status != "RESOLVED" || resolution.TripStatus != "CANCELLED" || resolution.Disruption.EndTime == "" {
		t.Fatalf("resolved without resume: %+v", resolution)
	}
	f.request(t, "POST", item+"/resume", map[string]string{"first_stop_schedule_id": "occurrence-3"}, headers, http.StatusBadRequest)
	f.clock = f.clock.Add(time.Minute)
	resumption := decode[store.DisruptionChange](t, f.request(t, "POST", item+"/resume", resume, headers, http.StatusOK))
	if resumption.TripStatus != "DELAYED" || resumption.DelayMinutes != 6 || resumption.Disruption.ResumedAt == "" {
		t.Fatalf("resume did not restore the delay: %+v", resumption)
	}
	f.request(t, "POST", item+"/resume", resume, headers, http.StatusConflict)

	f.cookie = nil
	history := decode[store.DisruptionHistory](t, f.request(t, "GET", base+"/disruptions", nil, nil, http.StatusOK))
	if history.CurrentDisruptionID != "" || len(history.Disruptions) != 1 || history.Disruptions[0].ResumedAt == "" {
		t.Fatalf("history after resume: %+v", history)
	}
	schedule := decode[store.TripStopSchedules](t, f.request(t, "GET", base+"/stop-schedules", nil, nil, http.StatusOK))
	if schedule.Disruption != nil || schedule.Stops[2].ServiceEffect != "" || schedule.Stops[2].EstimatedArrival != "2026-12-05T08:26:00Z" {
		t.Fatalf("resumed public schedule: %+v", schedule)
	}
	trip := decode[domain.ProjectedTrip](t, f.request(t, "GET", base, nil, nil, http.StatusOK))
	if trip.TripInstanceID != tripID || trip.Status != domain.TripStatusDelayed ||
		len(trip.Stops) != 4 || trip.Stops[2].EstimatedArrivalUTC == nil ||
		trip.Stops[2].EstimatedArrivalUTC.Format(time.RFC3339) != "2026-12-05T08:26:00Z" {
		t.Fatalf("unexpected resumed trip projection: %+v", trip)
	}
	f.request(t, "GET", "/api/trips/unknown/disruptions", nil, nil, http.StatusNotFound)
}

func seedDisruptionTrip(t *testing.T, f *authFixture) string {
	t.Helper()
	ctx := context.Background()
	start := time.Date(2026, 12, 5, 8, 0, 0, 0, time.UTC)
	if err := f.db.SeedNetwork(ctx, start); err != nil {
		t.Fatal(err)
	}
	trips, err := f.db.Trips(ctx, "2026-12-05", "")
	if err != nil || len(trips) == 0 {
		t.Fatalf("seeded trips: %v", err)
	}
	stops, err := f.db.LineStops(ctx, trips[0].LineID)
	if err != nil || len(stops) < 4 {
		t.Fatalf("seeded stops: %v", err)
	}
	db, err := sql.Open("sqlite", f.dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for i, id := range []string{"occurrence-1", "occurrence-2", "occurrence-3", "occurrence-4"} {
		at := start.Add(time.Duration(i) * 10 * time.Minute).Format(time.RFC3339)
		if _, err := db.Exec(`INSERT INTO stop_schedules
            (id, trip_instance_id, stop_id, sequence_order, scheduled_arrival, scheduled_departure, estimated_arrival)
            VALUES (?, ?, ?, ?, ?, ?, ?)`, id, trips[0].ID, stops[i].ID, i+1, at, at, at); err != nil {
			t.Fatal(err)
		}
	}
	return trips[0].ID
}
