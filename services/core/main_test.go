package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHealthEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := newRouter()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/health", nil)

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	var response struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Status != "ok" {
		t.Errorf("expected status body %q, got %q", "ok", response.Status)
	}
}

func TestHelloEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := newRouter()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/hello", nil)

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	var response struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	want := "Hello from MetroIsJustABus backend"
	if response.Message != want {
		t.Errorf("expected message %q, got %q", want, response.Message)
	}
}

func TestStartupServesSeededTripTimeline(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := newRouter()
	const id = "4ea49409-ffbb-5ba8-a1e5-8473809e35ee"
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/trips/"+id, nil))
	if response.Code != http.StatusOK {
		t.Fatalf("seeded trip: %d %s", response.Code, response.Body)
	}
	var trip struct {
		ID     string `json:"id"`
		LineID string `json:"line_id"`
		Stops  []struct {
			ID      string `json:"stop_id"`
			Name    string `json:"name"`
			Arrival string `json:"scheduled_arrival_utc"`
		} `json:"stops"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &trip); err != nil {
		t.Fatal(err)
	}
	if trip.ID != id || trip.LineID != "L3" || len(trip.Stops) != 9 {
		t.Fatalf("unexpected seeded trip: %+v", trip)
	}
	if first, last := trip.Stops[0], trip.Stops[8]; first.Name != "Coimbra-B" ||
		first.ID != "ca49fd23-b99b-5e27-80b3-fff6be8b0a30" || first.Arrival != "2026-12-08T09:00:00Z" ||
		last.Name != "República" || last.Arrival != "2026-12-08T09:16:00Z" {
		t.Fatalf("unexpected terminal stops: %+v / %+v", first, last)
	}

	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/trips/00000000-0000-4000-8000-000000000001", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("unknown trip: %d %s", response.Code, response.Body)
	}
}
