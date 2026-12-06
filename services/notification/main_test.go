package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jlduni/projectmetroasd/services/notification/internal/consumer"
)

func getHealth(t *testing.T, brokerState func() string) (int, map[string]string) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	newRouter(brokerState).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))
	var body map[string]string
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return recorder.Code, body
}

// CI-02, NFR7: GET /health returns 200 and {"status":"ok"}, plus the broker state (EV-05).
func TestHealthEndpoint(t *testing.T) {
	code, body := getHealth(t, func() string { return consumer.StateConnected })
	if code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, code)
	}
	if body["status"] != "ok" || body["broker"] != consumer.StateConnected {
		t.Errorf("unexpected body %v", body)
	}
}

// EV-05, NFR1: with the broker unreachable the consumer keeps retrying in the background and
// /health still answers 200, reporting the broker as disconnected.
func TestHealthStaysUpWhenBrokerIsDown(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	cfg := consumer.DefaultConfig("amqp://guest:guest@127.0.0.1:1/")
	cfg.DialTimeout = 200 * time.Millisecond
	c := consumer.New(cfg, consumer.LogHandler(logger), logger)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	go c.Run(ctx)
	time.Sleep(300 * time.Millisecond) // let at least one connection attempt fail

	code, body := getHealth(t, c.State)
	if code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, code)
	}
	if body["status"] != "ok" || body["broker"] != consumer.StateDisconnected {
		t.Errorf("unexpected body %v", body)
	}
}
