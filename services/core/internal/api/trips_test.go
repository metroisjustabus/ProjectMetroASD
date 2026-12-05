package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jlduni/projectmetroasd/services/core/internal/domain"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

type stubTripReader struct {
	trip          domain.TripInstance
	tripErr       error
	disruptions   []domain.Disruption
	disruptionErr error
}

func (s stubTripReader) GetTripInstance(context.Context, string) (domain.TripInstance, error) {
	if s.tripErr != nil {
		return domain.TripInstance{}, s.tripErr
	}
	return s.trip, nil
}

func (s stubTripReader) ListActiveDisruptions(context.Context) ([]domain.Disruption, error) {
	if s.disruptionErr != nil {
		return nil, s.disruptionErr
	}
	return s.disruptions, nil
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func mustUTC(t *testing.T, raw string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		t.Fatalf("parse time %q: %v", raw, err)
	}
	return parsed.UTC()
}

func TestHealthEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router, err := NewRouter(store.NewMemoryTripStore(nil, nil), discardLogger())
	if err != nil {
		t.Fatalf("NewRouter unexpected error: %v", err)
	}

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Status != "ok" {
		t.Errorf("status = %q, want %q", body.Status, "ok")
	}
}

func TestGetTripByIDMatchesDesignContract(t *testing.T) {
	gin.SetMode(gin.TestMode)

	trip := domain.TripInstance{
		TripInstanceID: "trip-2026-12-02-L12-0805",
		LineID:         "L12",
		Stops: []domain.ScheduledStop{
			{
				StopID:              "S01",
				Name:                "Estação Central",
				ScheduledArrivalUTC: mustUTC(t, "2026-12-02T08:05:00Z"),
			},
		},
	}
	delay := domain.Disruption{
		ID:             "DIS-01",
		Type:           domain.DisruptionTypeDelay,
		Scope:          domain.DisruptionScopeTrip,
		Status:         domain.DisruptionStateActive,
		TripInstanceID: trip.TripInstanceID,
		DelayMinutes:   10,
		Message:        "Traffic congestion on Avenida Central",
	}

	router, err := NewRouter(store.NewMemoryTripStore([]domain.TripInstance{trip}, []domain.Disruption{delay}), discardLogger())
	if err != nil {
		t.Fatalf("NewRouter unexpected error: %v", err)
	}

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/trips/trip-2026-12-02-L12-0805", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body=%s)", recorder.Code, http.StatusOK, recorder.Body.String())
	}

	var payload map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if payload["tripInstanceId"] != "trip-2026-12-02-L12-0805" {
		t.Errorf("tripInstanceId = %v", payload["tripInstanceId"])
	}
	if payload["lineId"] != "L12" {
		t.Errorf("lineId = %v", payload["lineId"])
	}
	if payload["status"] != "DELAYED" {
		t.Errorf("status = %v", payload["status"])
	}

	disruption, ok := payload["disruption"].(map[string]any)
	if !ok {
		t.Fatalf("disruption = %T, want object", payload["disruption"])
	}
	if disruption["type"] != "DELAY" {
		t.Errorf("disruption.type = %v", disruption["type"])
	}
	if disruption["delayMinutes"] != float64(10) {
		t.Errorf("disruption.delayMinutes = %v", disruption["delayMinutes"])
	}
	if val, exists := disruption["divertedToLine"]; !exists || val != nil {
		t.Errorf("disruption.divertedToLine = (%v, exists=%v), want (nil, true)", val, exists)
	}
	if disruption["message"] != "Traffic congestion on Avenida Central" {
		t.Errorf("disruption.message = %v", disruption["message"])
	}

	stops, ok := payload["stops"].([]any)
	if !ok || len(stops) != 1 {
		t.Fatalf("stops = %#v, want 1 item", payload["stops"])
	}
	firstStop := stops[0].(map[string]any)
	if firstStop["stopId"] != "S01" {
		t.Errorf("stopId = %v", firstStop["stopId"])
	}
	if firstStop["name"] != "Estação Central" {
		t.Errorf("name = %v", firstStop["name"])
	}
	if firstStop["scheduledArrivalUtc"] != "2026-12-02T08:05:00Z" {
		t.Errorf("scheduledArrivalUtc = %v", firstStop["scheduledArrivalUtc"])
	}
	if firstStop["estimatedArrivalUtc"] != "2026-12-02T08:15:00Z" {
		t.Errorf("estimatedArrivalUtc = %v", firstStop["estimatedArrivalUtc"])
	}
	if firstStop["stopStatus"] != "DELAYED" {
		t.Errorf("stopStatus = %v", firstStop["stopStatus"])
	}
}

func TestGetTripByIDAllOperationalStates(t *testing.T) {
	gin.SetMode(gin.TestMode)

	lisbonPlusOne := time.FixedZone("WEST", 3600)
	trips := []domain.TripInstance{
		{
			TripInstanceID: "trip-on-time",
			LineID:         "L1",
			Stops: []domain.ScheduledStop{
				{
					StopID:              "S01",
					Name:                "Praça da República",
					ScheduledArrivalUTC: time.Date(2026, 7, 15, 9, 0, 0, 0, lisbonPlusOne),
				},
			},
		},
		{
			TripInstanceID: "trip-cancelled",
			LineID:         "L2",
			Stops: []domain.ScheduledStop{
				{
					StopID:              "S01",
					Name:                "Estação Central",
					ScheduledArrivalUTC: mustUTC(t, "2026-12-02T09:00:00Z"),
				},
			},
		},
		{
			TripInstanceID: "trip-diverted",
			LineID:         "L2",
			Stops: []domain.ScheduledStop{
				{
					StopID:              "S01",
					Name:                "Estação Central",
					ScheduledArrivalUTC: mustUTC(t, "2026-12-02T17:00:00Z"),
				},
				{
					StopID:              "S02",
					Name:                "Baixa",
					ScheduledArrivalUTC: mustUTC(t, "2026-12-02T17:10:00Z"),
				},
			},
		},
	}
	disruptions := []domain.Disruption{
		{
			ID:             "DIS-CANCEL",
			Type:           domain.DisruptionTypeCancellation,
			Scope:          domain.DisruptionScopeTrip,
			Status:         domain.DisruptionStateActive,
			TripInstanceID: "trip-cancelled",
			Message:        "Trip cancelled",
		},
		{
			ID:             "DIS-DIVERT",
			Type:           domain.DisruptionTypeDiversion,
			Scope:          domain.DisruptionScopeTrip,
			Status:         domain.DisruptionStateActive,
			TripInstanceID: "trip-diverted",
			DivertedToLine: "L1",
			SkippedStopIDs: []string{"S02"},
			ReplacementStops: []domain.ScheduledStop{
				{
					StopID:              "S09",
					Name:                "Portagem",
					ScheduledArrivalUTC: mustUTC(t, "2026-12-02T17:12:00Z"),
				},
			},
			Message: "Diverted to L1",
		},
	}

	router, err := NewRouter(store.NewMemoryTripStore(trips, disruptions), discardLogger())
	if err != nil {
		t.Fatalf("NewRouter unexpected error: %v", err)
	}

	t.Run("ON_TIME normalizes timestamps to UTC and returns null disruption", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/trips/trip-on-time", nil)
		router.ServeHTTP(recorder, req)

		if recorder.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
		}

		var got domain.ProjectedTrip
		if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if got.Status != domain.TripStatusOnTime || got.Disruption != nil {
			t.Fatalf("got status=%q disruption=%+v, want ON_TIME with nil disruption", got.Status, got.Disruption)
		}
		if !got.Stops[0].ScheduledArrivalUTC.Equal(mustUTC(t, "2026-07-15T08:00:00Z")) {
			t.Errorf("ScheduledArrivalUTC = %v, want 2026-07-15T08:00:00Z", got.Stops[0].ScheduledArrivalUTC)
		}
	})

	t.Run("CANCELLED trip returns cancelled stop with null estimate", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/trips/trip-cancelled", nil)
		router.ServeHTTP(recorder, req)

		if recorder.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
		}

		var got domain.ProjectedTrip
		if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if got.Status != domain.TripStatusCancelled {
			t.Fatalf("Status = %q, want %q", got.Status, domain.TripStatusCancelled)
		}
		if got.Stops[0].StopStatus != domain.StopStatusCancelled || got.Stops[0].EstimatedArrivalUTC != nil {
			t.Errorf("stop = %+v, want CANCELLED with nil estimate", got.Stops[0])
		}
	})

	t.Run("DIVERTED trip returns NOT_SERVED and DIVERTED_FROM_LINE stops", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/trips/trip-diverted", nil)
		router.ServeHTTP(recorder, req)

		if recorder.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
		}

		var got domain.ProjectedTrip
		if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if got.Status != domain.TripStatusDiverted {
			t.Fatalf("Status = %q, want %q", got.Status, domain.TripStatusDiverted)
		}
		if got.Disruption == nil || got.Disruption.DivertedToLine == nil || *got.Disruption.DivertedToLine != "L1" {
			t.Fatalf("Disruption = %+v, want divertedToLine=L1", got.Disruption)
		}
		if len(got.Stops) != 3 {
			t.Fatalf("len(Stops) = %d, want 3", len(got.Stops))
		}
		if got.Stops[1].StopStatus != domain.StopStatusNotServed {
			t.Errorf("Stops[1].StopStatus = %q, want %q", got.Stops[1].StopStatus, domain.StopStatusNotServed)
		}
		if got.Stops[2].StopStatus != domain.StopStatusDivertedFromLine {
			t.Errorf("Stops[2].StopStatus = %q, want %q", got.Stops[2].StopStatus, domain.StopStatusDivertedFromLine)
		}
		if got.Stops[2].DivertedFromLine == nil || *got.Stops[2].DivertedFromLine != "L2" {
			t.Errorf("Stops[2].DivertedFromLine = %v, want L2", got.Stops[2].DivertedFromLine)
		}
	})
}

func TestGetTripByIDErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("returns 404 when trip instance does not exist", func(t *testing.T) {
		router, err := NewRouter(store.NewMemoryTripStore(nil, nil), discardLogger())
		if err != nil {
			t.Fatalf("NewRouter unexpected error: %v", err)
		}

		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/trips/unknown-trip", nil)
		router.ServeHTTP(recorder, req)

		if recorder.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
		}

		var body ErrorResponse
		if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
			t.Fatalf("decode error response: %v", err)
		}
		if body.Error == "" {
			t.Error("expected non-empty error message")
		}
	})

	t.Run("returns 400 when tripInstanceId is blank", func(t *testing.T) {
		router, err := NewRouter(store.NewMemoryTripStore(nil, nil), discardLogger())
		if err != nil {
			t.Fatalf("NewRouter unexpected error: %v", err)
		}

		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/trips/%20", nil)
		router.ServeHTTP(recorder, req)

		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 500 when trip lookup fails unexpectedly", func(t *testing.T) {
		router, err := NewRouter(stubTripReader{tripErr: errors.New("db unavailable")}, discardLogger())
		if err != nil {
			t.Fatalf("NewRouter unexpected error: %v", err)
		}

		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/trips/trip-1", nil)
		router.ServeHTTP(recorder, req)

		if recorder.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
		}
	})

	t.Run("returns 500 when disruption lookup fails unexpectedly", func(t *testing.T) {
		router, err := NewRouter(stubTripReader{
			trip:          domain.TripInstance{TripInstanceID: "trip-1", LineID: "L1"},
			disruptionErr: errors.New("db timeout"),
		}, discardLogger())
		if err != nil {
			t.Fatalf("NewRouter unexpected error: %v", err)
		}

		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/trips/trip-1", nil)
		router.ServeHTTP(recorder, req)

		if recorder.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
		}
	})
}

func TestNewRouterValidation(t *testing.T) {
	if _, err := NewRouter(nil, discardLogger()); err == nil {
		t.Fatal("expected error for nil trip store, got nil")
	}
}
