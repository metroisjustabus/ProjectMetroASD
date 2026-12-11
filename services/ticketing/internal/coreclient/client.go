package coreclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Errors returned by TripExists.
var (
	// ErrTripNotFound: Core answered 404 for the trip instance.
	ErrTripNotFound = errors.New("trip instance not found in Core")
	// ErrUnavailable: Core did not answer usefully after every attempt (timeout, network, 5xx).
	ErrUnavailable = errors.New("core service unavailable")
)

// TripPath is the Core endpoint that confirms a trip instance exists
// (contracts/openapi/core.yaml; to be confirmed with task 20 — kept in one constant).
const TripPath = "/api/trips/%s"

// Client calls Core with a timeout per attempt, bounded retries and exponential backoff (NFR2).
type Client struct {
	BaseURL  string
	HTTP     *http.Client
	Attempts int
	Backoff  time.Duration // wait before the 2nd attempt; doubles after each retry
	sleep    func(context.Context, time.Duration) error
}

// New builds a client with the spec 004 defaults: 2 s per attempt, 3 attempts, 100 ms backoff.
func New(baseURL string) *Client {
	return &Client{
		BaseURL:  strings.TrimRight(baseURL, "/"),
		HTTP:     &http.Client{Timeout: 2 * time.Second},
		Attempts: 3,
		Backoff:  100 * time.Millisecond,
	}
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// TripExists returns nil when Core confirms the trip, ErrTripNotFound on 404 and ErrUnavailable
// when Core cannot be reached (the caller then falls back to the known_trips cache).
func (c *Client) TripExists(ctx context.Context, tripInstanceID string) error {
	_, err := c.TripCapacity(ctx, tripInstanceID)
	return err
}

// FR15: zero means the old Core did not expose a positive capacity.
func (c *Client) TripCapacity(ctx context.Context, tripInstanceID string) (int, error) {
	if c.BaseURL == "" {
		return 0, fmt.Errorf("%w: CORE_URL is not set", ErrUnavailable)
	}
	sleep := c.sleep
	if sleep == nil {
		sleep = sleepCtx
	}
	target := c.BaseURL + fmt.Sprintf(TripPath, url.PathEscape(tripInstanceID))
	wait := c.Backoff
	var lastErr error
	for attempt := 1; attempt <= c.Attempts; attempt++ {
		if attempt > 1 {
			if err := sleep(ctx, wait); err != nil {
				return 0, fmt.Errorf("%w: %v", ErrUnavailable, err)
			}
			wait *= 2
		}
		status, capacity, err := c.get(ctx, target)
		switch {
		case err != nil:
			lastErr = err
		case status == http.StatusOK:
			return capacity, nil
		case status == http.StatusNotFound:
			return 0, ErrTripNotFound
		case status >= 500:
			lastErr = fmt.Errorf("core answered %d", status)
		default:
			// Other 4xx will not change on retry.
			return 0, fmt.Errorf("%w: core answered %d", ErrUnavailable, status)
		}
	}
	return 0, fmt.Errorf("%w: %v", ErrUnavailable, lastErr)
}

func (c *Client) get(ctx context.Context, target string) (int, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return 0, 0, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()
	var payload struct {
		MaxCapacity int `json:"max_capacity"`
	}
	if resp.StatusCode == http.StatusOK {
		if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload); err != nil || payload.MaxCapacity <= 0 {
			payload.MaxCapacity = 0 // old Core or invalid optional capacity; existence is still confirmed.
		}
	}
	return resp.StatusCode, payload.MaxCapacity, nil
}
