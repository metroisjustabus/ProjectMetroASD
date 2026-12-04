package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

func TestHealthEndpoint(t *testing.T) {
	router := testCoreRouter(t)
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
	router := testCoreRouter(t)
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

func testCoreRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	network, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "core.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { network.Close() })
	return newRouter(network)
}

func TestFrontendFallbackAndAPINotFound(t *testing.T) {
	router := testCoreRouter(t)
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
