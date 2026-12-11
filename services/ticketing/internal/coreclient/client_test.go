package coreclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// fakeCore answers with the given statuses in order (the last one repeats) and counts calls.
func fakeCore(t *testing.T, delay time.Duration, statuses ...int) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := int(calls.Add(1))
		if r.URL.Path != "/api/trips/trip-1" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if delay > 0 {
			time.Sleep(delay)
		}
		i := n - 1
		if i >= len(statuses) {
			i = len(statuses) - 1
		}
		w.WriteHeader(statuses[i])
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

func testClient(url string) (*Client, *[]time.Duration) {
	c := New(url)
	c.HTTP.Timeout = 50 * time.Millisecond
	waits := &[]time.Duration{}
	c.sleep = func(_ context.Context, d time.Duration) error { *waits = append(*waits, d); return nil }
	return c, waits
}

func TestTripExistsOK(t *testing.T) {
	srv, calls := fakeCore(t, 0, 200)
	c, _ := testClient(srv.URL)
	if err := c.TripExists(context.Background(), "trip-1"); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatalf("calls = %d", calls.Load())
	}
}

func TestTripNotFoundIsNotRetried(t *testing.T) {
	srv, calls := fakeCore(t, 0, 404)
	c, _ := testClient(srv.URL)
	if err := c.TripExists(context.Background(), "trip-1"); !errors.Is(err, ErrTripNotFound) {
		t.Fatalf("want ErrTripNotFound, got %v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("404 was retried: %d calls", calls.Load())
	}
}

func TestRetriesWithBackoffThenSucceeds(t *testing.T) {
	srv, calls := fakeCore(t, 0, 503, 500, 200)
	c, waits := testClient(srv.URL)
	if err := c.TripExists(context.Background(), "trip-1"); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 {
		t.Fatalf("calls = %d", calls.Load())
	}
	if len(*waits) != 2 || (*waits)[0] != 100*time.Millisecond || (*waits)[1] != 200*time.Millisecond {
		t.Fatalf("backoff = %v", *waits)
	}
}

func TestSlowCoreTimesOutAfterThreeAttempts(t *testing.T) {
	srv, calls := fakeCore(t, 200*time.Millisecond, 200)
	c, _ := testClient(srv.URL)
	if err := c.TripExists(context.Background(), "trip-1"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("want ErrUnavailable, got %v", err)
	}
	if calls.Load() != 3 {
		t.Fatalf("want 3 attempts, got %d", calls.Load())
	}
}

func TestUnreachableAndUnconfigured(t *testing.T) {
	c, _ := testClient("http://127.0.0.1:1")
	if err := c.TripExists(context.Background(), "trip-1"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("want ErrUnavailable, got %v", err)
	}
	if err := New("").TripExists(context.Background(), "trip-1"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("empty CORE_URL: want ErrUnavailable, got %v", err)
	}
}

func TestTripCapacityOptionalAndPositive(t *testing.T) {
	for _, tt := range []struct {
		body string
		want int
	}{{`{"max_capacity":40}`, 40}, {`{}`, 0}, {`{"max_capacity":-5}`, 0}, {`{"max_capacity":"40"}`, 0}} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(tt.body)) }))
		n, err := New(srv.URL).TripCapacity(context.Background(), "trip-1")
		srv.Close()
		if err != nil || n != tt.want {
			t.Fatalf("got %d %v want %d", n, err, tt.want)
		}
	}
}
