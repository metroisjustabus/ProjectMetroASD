package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

func TestHealthEndpoint(t *testing.T) {
	router := testCoreRouter(t, false)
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
	router := testCoreRouter(t, false)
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

func testCoreRouter(t *testing.T, seed bool) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	network, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "core.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { network.Close() })
	if seed {
		demoDate := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
		if err := network.SeedNetwork(context.Background(), demoDate); err != nil {
			t.Fatal(err)
		}
	}
	router, err := newRouter(network)
	if err != nil {
		t.Fatal(err)
	}
	return router
}

func TestFrontendFallbackAndAPINotFound(t *testing.T) {
	router := testCoreRouter(t, false)
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "static"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "static", "index.html"), []byte("<html>frontend</html>"), 0644); err != nil {
		t.Fatal(err)
	}
	base, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(base); err != nil {
			t.Error(err)
		}
	})

	web := httptest.NewRecorder()
	router.ServeHTTP(web, httptest.NewRequest(http.MethodGet, "/network", nil))
	if !strings.Contains(web.Body.String(), "<html>frontend</html>") {
		t.Fatalf("frontend fallback response: %s", web.Body)
	}
	api := httptest.NewRecorder()
	router.ServeHTTP(api, httptest.NewRequest(http.MethodGet, "/api/missing", nil))
	if api.Code != http.StatusNotFound || !strings.HasPrefix(api.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("unknown API response: %d %s", api.Code, api.Body)
	}
}

func TestStartupServesSeededTripTimeline(t *testing.T) {
	router := testCoreRouter(t, true)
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

func TestRequestIDInHeaderAccessLogAndErrorLog(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Capture all logs as JSON in a buffer, and restore the real logger afterwards.
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	network, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "core.db"))
	if err != nil {
		t.Fatal(err)
	}
	router, err := newRouter(network)
	if err != nil {
		t.Fatal(err)
	}
	// Closing the database makes the trip lookup fail with an unexpected error,
	// which reaches the 500 branch in GetTripByID.
	if err := network.Close(); err != nil {
		t.Fatal(err)
	}

	const id = "test-req-123"
	request := httptest.NewRequest(http.MethodGet, "/api/trips/some-trip", nil)
	request.Header.Set("X-Request-ID", id)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d: %s", response.Code, response.Body)
	}
	if got := response.Header().Get("X-Request-ID"); got != id {
		t.Fatalf("response header X-Request-ID = %q, want %q", got, id)
	}

	var access, failure bool
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("log line is not JSON: %q", line)
		}
		if entry["request_id"] != id {
			continue
		}
		switch entry["msg"] {
		case "http request":
			access = true
		case "failed to retrieve trip instance":
			failure = entry["level"] == "ERROR"
		}
	}
	if !access || !failure {
		t.Fatalf("request_id %q missing from access log (%v) or error log (%v):\n%s", id, access, failure, logs.String())
	}
}

func TestHealthReturns503WhenDatabaseClosed(t *testing.T) {
	gin.SetMode(gin.TestMode)

	network, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "core.db"))
	if err != nil {
		t.Fatal(err)
	}
	router, err := newRouter(network)
	if err != nil {
		t.Fatal(err)
	}

	check := func() int {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))
		return response.Code
	}

	if got := check(); got != http.StatusOK {
		t.Fatalf("with database open: expected 200, got %d", got)
	}
	if err := network.Close(); err != nil {
		t.Fatal(err)
	}
	if got := check(); got != http.StatusServiceUnavailable {
		t.Fatalf("with database closed: expected 503, got %d", got)
	}
}

// Spec 036, D5: production creates its staff account; a missing or mistyped profile does not.
func TestProvisionsStaffOnlyInKnownProfiles(t *testing.T) {
	for profile, want := range map[string]bool{
		"development": true, "test": true, "production": true, "": false, "prod": false, "demo": false,
	} {
		if got := provisionsStaff(profile); got != want {
			t.Errorf("provisionsStaff(%q) = %v, want %v", profile, got, want)
		}
	}
}
