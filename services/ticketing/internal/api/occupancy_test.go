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

	"github.com/gin-gonic/gin"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/domain"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/store"
)

type failingOccupancyStore struct {
	err error
}

func (f failingOccupancyStore) GetTripOccupancy(context.Context, string) (store.TripOccupancy, error) {
	return store.TripOccupancy{}, f.err
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestHealthEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router, err := NewRouter(store.NewMemoryOccupancyStore(), domain.DefaultOccupancyThresholds(), discardLogger())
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

func TestGetTripOccupancySuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	occupancyStore := store.NewMemoryOccupancyStore(
		store.TripOccupancy{
			TripInstanceID:   "trip-2026-12-02-L12-0805",
			CurrentOccupancy: 46,
			MaxCapacity:      50,
		},
		store.TripOccupancy{
			TripInstanceID:   "trip-low",
			CurrentOccupancy: 10,
			MaxCapacity:      50,
		},
		store.TripOccupancy{
			TripInstanceID:   "trip-medium",
			CurrentOccupancy: 55,
			MaxCapacity:      80,
		},
		store.TripOccupancy{
			TripInstanceID:   "trip-zero-cap",
			CurrentOccupancy: 0,
			MaxCapacity:      0,
		},
	)

	router, err := NewRouter(occupancyStore, domain.DefaultOccupancyThresholds(), discardLogger())
	if err != nil {
		t.Fatalf("NewRouter unexpected error: %v", err)
	}

	tests := []struct {
		name     string
		tripID   string
		wantBody OccupancyResponse
	}{
		{
			name:   "design example full capacity",
			tripID: "trip-2026-12-02-L12-0805",
			wantBody: OccupancyResponse{
				TripInstanceID:      "trip-2026-12-02-L12-0805",
				CurrentOccupancy:    46,
				MaxCapacity:         50,
				OccupancyPercentage: 92,
				CapacityStatus:      domain.CapacityFull,
			},
		},
		{
			name:   "low capacity",
			tripID: "trip-low",
			wantBody: OccupancyResponse{
				TripInstanceID:      "trip-low",
				CurrentOccupancy:    10,
				MaxCapacity:         50,
				OccupancyPercentage: 20,
				CapacityStatus:      domain.CapacityLow,
			},
		},
		{
			name:   "medium capacity",
			tripID: "trip-medium",
			wantBody: OccupancyResponse{
				TripInstanceID:      "trip-medium",
				CurrentOccupancy:    55,
				MaxCapacity:         80,
				OccupancyPercentage: 68,
				CapacityStatus:      domain.CapacityMedium,
			},
		},
		{
			name:   "zero capacity returns UNAVAILABLE",
			tripID: "trip-zero-cap",
			wantBody: OccupancyResponse{
				TripInstanceID:      "trip-zero-cap",
				CurrentOccupancy:    0,
				MaxCapacity:         0,
				OccupancyPercentage: 0,
				CapacityStatus:      domain.CapacityUnavailable,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/api/occupancy/"+tc.tripID, nil)
			router.ServeHTTP(recorder, req)

			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d (body=%s)", recorder.Code, http.StatusOK, recorder.Body.String())
			}

			rawBytes := recorder.Body.Bytes()
			var rawMap map[string]any
			if err := json.Unmarshal(rawBytes, &rawMap); err != nil {
				t.Fatalf("unmarshal raw map: %v", err)
			}
			for _, key := range []string{"tripInstanceId", "currentOccupancy", "maxCapacity", "occupancyPercentage", "capacityStatus"} {
				if _, ok := rawMap[key]; !ok {
					t.Errorf("missing expected JSON field %q in %s", key, string(rawBytes))
				}
			}

			var got OccupancyResponse
			if err := json.Unmarshal(rawBytes, &got); err != nil {
				t.Fatalf("unmarshal OccupancyResponse: %v", err)
			}
			if got != tc.wantBody {
				t.Errorf("got %+v, want %+v", got, tc.wantBody)
			}
		})
	}
}

func TestGetTripOccupancyCustomThresholds(t *testing.T) {
	gin.SetMode(gin.TestMode)

	occupancyStore := store.NewMemoryOccupancyStore(store.TripOccupancy{
		TripInstanceID:   "trip-custom",
		CurrentOccupancy: 35,
		MaxCapacity:      100,
	})
	thresholds := domain.OccupancyThresholds{MediumPercent: 30, FullPercent: 75}

	router, err := NewRouter(occupancyStore, thresholds, discardLogger())
	if err != nil {
		t.Fatalf("NewRouter unexpected error: %v", err)
	}

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/occupancy/trip-custom", nil)
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	var got OccupancyResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.CapacityStatus != domain.CapacityMedium {
		t.Errorf("CapacityStatus = %q, want %q", got.CapacityStatus, domain.CapacityMedium)
	}
}

func TestGetTripOccupancyErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("returns 404 when trip instance does not exist", func(t *testing.T) {
		router, err := NewRouter(store.NewMemoryOccupancyStore(), domain.DefaultOccupancyThresholds(), discardLogger())
		if err != nil {
			t.Fatalf("NewRouter unexpected error: %v", err)
		}

		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/occupancy/unknown-trip", nil)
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
		router, err := NewRouter(store.NewMemoryOccupancyStore(), domain.DefaultOccupancyThresholds(), discardLogger())
		if err != nil {
			t.Fatalf("NewRouter unexpected error: %v", err)
		}

		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/occupancy/%20", nil)
		router.ServeHTTP(recorder, req)

		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 500 on unexpected store failure", func(t *testing.T) {
		router, err := NewRouter(failingOccupancyStore{err: errors.New("db connection failed")}, domain.DefaultOccupancyThresholds(), discardLogger())
		if err != nil {
			t.Fatalf("NewRouter unexpected error: %v", err)
		}

		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/occupancy/trip-1", nil)
		router.ServeHTTP(recorder, req)

		if recorder.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
		}
	})
}

func TestNewRouterValidation(t *testing.T) {
	t.Run("rejects nil store", func(t *testing.T) {
		if _, err := NewRouter(nil, domain.DefaultOccupancyThresholds(), discardLogger()); err == nil {
			t.Fatal("expected error for nil store, got nil")
		}
	})

	t.Run("rejects invalid thresholds", func(t *testing.T) {
		invalid := domain.OccupancyThresholds{MediumPercent: 90, FullPercent: 50}
		if _, err := NewRouter(store.NewMemoryOccupancyStore(), invalid, discardLogger()); err == nil {
			t.Fatal("expected error for invalid thresholds, got nil")
		}
	})
}
