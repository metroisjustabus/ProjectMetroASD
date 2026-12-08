package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/jlduni/projectmetroasd/services/notification/internal/consumer"
	"github.com/jlduni/projectmetroasd/services/notification/internal/domain"
	"github.com/jlduni/projectmetroasd/services/notification/internal/store"
)

const (
	secret = "test-secret"
	alice  = "8b9c0d1e-2f3a-4b4c-9d5e-6f7a8b9c0d1e"
	bob    = "9c0d1e2f-3a4b-4c5d-8e6f-7a8b9c0d1e2f"
	lineA  = "3c4d5e6f-7a8b-4c9d-8e1f-2a3b4c5d6e7f"
	lineB  = "4d5e6f7a-8b9c-4d0e-9f2a-3b4c5d6e7f80"
)

var now = time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)

type testServer struct {
	t      *testing.T
	router *gin.Engine
	store  *store.Store
}

func newTestServer(t *testing.T, brokerState func() string) *testServer {
	t.Helper()
	gin.SetMode(gin.TestMode)
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "n.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	r := NewRouter(st, Config{
		JWTSecret:   []byte(secret),
		Logger:      slog.New(slog.NewJSONHandler(io.Discard, nil)),
		Now:         func() time.Time { return now },
		BrokerState: brokerState,
	})
	return &testServer{t: t, router: r, store: st}
}

// token mints a JWT in the D3 format (HS256, sub, role, exp).
func token(t *testing.T, sub, role string, exp time.Time, key string) string {
	t.Helper()
	claims := jwt.MapClaims{"role": role, "exp": exp.Unix()}
	if sub != "" {
		claims["sub"] = sub
	}
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(key))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func passenger(t *testing.T, user string) string {
	return token(t, user, RolePassenger, now.Add(time.Hour), secret)
}

func (s *testServer) do(method, path, tok, body string) *httptest.ResponseRecorder {
	s.t.Helper()
	var r io.Reader
	if body != "" {
		r = bytes.NewBufferString(body)
	}
	req := httptest.NewRequest(method, path, r)
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.router.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return v
}

func expect(t *testing.T, rec *httptest.ResponseRecorder, status int) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status %d, want %d; body %s", rec.Code, status, rec.Body.String())
	}
}

func subBody(targetType, targetID string) string {
	return `{"target_type":"` + targetType + `","target_id":"` + targetID + `"}`
}

// SUB-02: every protected route rejects bad tokens with 401 and STAFF with 403.
func TestAuth(t *testing.T) {
	s := newTestServer(t, nil)
	routes := [][2]string{
		{http.MethodGet, "/api/subscriptions"}, {http.MethodPost, "/api/subscriptions"},
		{http.MethodPut, "/api/subscriptions/" + lineA}, {http.MethodDelete, "/api/subscriptions/" + lineA},
		{http.MethodGet, "/api/preferences"}, {http.MethodPut, "/api/preferences"},
	}
	unauthorized := map[string]string{
		"no token":     "",
		"garbage":      "not-a-jwt",
		"wrong key":    token(t, alice, RolePassenger, now.Add(time.Hour), "other-secret"),
		"expired":      token(t, alice, RolePassenger, now.Add(-time.Minute), secret),
		"no subject":   token(t, "", RolePassenger, now.Add(time.Hour), secret),
		"unknown role": token(t, alice, "ADMIN", now.Add(time.Hour), secret),
	}
	staff := token(t, alice, RoleStaff, now.Add(time.Hour), secret)
	for _, rt := range routes {
		for name, tok := range unauthorized {
			if rec := s.do(rt[0], rt[1], tok, "{}"); rec.Code != http.StatusUnauthorized {
				t.Errorf("%s %s with %s: %d, want 401", rt[0], rt[1], name, rec.Code)
			}
		}
		if rec := s.do(rt[0], rt[1], staff, "{}"); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s as STAFF: %d, want 403", rt[0], rt[1], rec.Code)
		}
	}
}

// SUB-03, FR18: create, list, change and remove; repeat create returns the same subscription.
func TestSubscriptionLifecycle(t *testing.T) {
	s := newTestServer(t, nil)
	tok := passenger(t, alice)

	rec := s.do(http.MethodPost, "/api/subscriptions", tok, subBody("LINE", lineA))
	expect(t, rec, http.StatusCreated)
	created := decode[map[string]string](t, rec)
	if created["target_type"] != "LINE" || created["target_id"] != lineA || created["created_at"] != "2026-12-11T08:00:00Z" {
		t.Errorf("unexpected body %v", created)
	}
	if _, leaked := created["user_id"]; leaked {
		t.Error("user_id must never be returned")
	}

	rec = s.do(http.MethodPost, "/api/subscriptions", tok, subBody("LINE", "3C4D5E6F-7A8B-4C9D-8E1F-2A3B4C5D6E7F"))
	expect(t, rec, http.StatusOK)
	if again := decode[map[string]string](t, rec); again["id"] != created["id"] {
		t.Errorf("repeat create returned %v, want id %s", again, created["id"])
	}

	rec = s.do(http.MethodGet, "/api/subscriptions", tok, "")
	expect(t, rec, http.StatusOK)
	if list := decode[[]map[string]string](t, rec); len(list) != 1 || list[0]["id"] != created["id"] {
		t.Fatalf("list = %v", list)
	}

	rec = s.do(http.MethodPut, "/api/subscriptions/"+created["id"], tok, subBody("TRIP_TEMPLATE", lineB))
	expect(t, rec, http.StatusOK)
	if upd := decode[map[string]string](t, rec); upd["target_type"] != "TRIP_TEMPLATE" || upd["target_id"] != lineB {
		t.Errorf("update returned %v", upd)
	}

	expect(t, s.do(http.MethodDelete, "/api/subscriptions/"+created["id"], tok, ""), http.StatusNoContent)
	expect(t, s.do(http.MethodDelete, "/api/subscriptions/"+created["id"], tok, ""), http.StatusNotFound)
	expect(t, s.do(http.MethodPut, "/api/subscriptions/"+created["id"], tok, subBody("LINE", lineA)), http.StatusNotFound)
	if list := decode[[]map[string]string](t, s.do(http.MethodGet, "/api/subscriptions", tok, "")); len(list) != 0 {
		t.Errorf("list after remove = %v, want []", list)
	}
}

// SUB-02: a passenger never sees or changes another passenger's subscriptions (404, no leak).
func TestSubscriptionsArePrivate(t *testing.T) {
	s := newTestServer(t, nil)
	rec := s.do(http.MethodPost, "/api/subscriptions", passenger(t, alice), subBody("STOP", lineA))
	expect(t, rec, http.StatusCreated)
	id := decode[map[string]string](t, rec)["id"]

	bobTok := passenger(t, bob)
	if list := decode[[]map[string]string](t, s.do(http.MethodGet, "/api/subscriptions", bobTok, "")); len(list) != 0 {
		t.Errorf("bob sees %v", list)
	}
	expect(t, s.do(http.MethodPut, "/api/subscriptions/"+id, bobTok, subBody("LINE", lineB)), http.StatusNotFound)
	expect(t, s.do(http.MethodDelete, "/api/subscriptions/"+id, bobTok, ""), http.StatusNotFound)
	if list := decode[[]map[string]string](t, s.do(http.MethodGet, "/api/subscriptions", passenger(t, alice), "")); len(list) != 1 {
		t.Errorf("alice's subscription must be untouched, got %v", list)
	}
}

// SUB-03: changing a subscription onto a target the passenger already follows is 409.
func TestUpdateToDuplicateIs409(t *testing.T) {
	s := newTestServer(t, nil)
	tok := passenger(t, alice)
	first := decode[map[string]string](t, s.do(http.MethodPost, "/api/subscriptions", tok, subBody("LINE", lineA)))
	s.do(http.MethodPost, "/api/subscriptions", tok, subBody("LINE", lineB))
	rec := s.do(http.MethodPut, "/api/subscriptions/"+first["id"], tok, subBody("LINE", lineB))
	expect(t, rec, http.StatusConflict)
	if e := decode[map[string]string](t, rec); e["error"] != "duplicate_subscription" {
		t.Errorf("error body %v", e)
	}
}

// SUB-05: invalid input is rejected with 400 and the error format of the contract. A user id in
// the body is an unknown field, so it can never override the token (AGENTS.md section 6).
func TestInvalidInputIs400(t *testing.T) {
	s := newTestServer(t, nil)
	tok := passenger(t, alice)
	cases := map[string][3]string{
		"bad json":            {http.MethodPost, "/api/subscriptions", `{"target_type":`},
		"empty body":          {http.MethodPost, "/api/subscriptions", ``},
		"null body":           {http.MethodPost, "/api/subscriptions", `null`},
		"unknown field":       {http.MethodPost, "/api/subscriptions", `{"target_type":"LINE","target_id":"` + lineA + `","extra":1}`},
		"user_id in body":     {http.MethodPost, "/api/subscriptions", `{"target_type":"LINE","target_id":"` + lineA + `","user_id":"` + bob + `"}`},
		"missing target_id":   {http.MethodPost, "/api/subscriptions", `{"target_type":"LINE"}`},
		"bad target_type":     {http.MethodPost, "/api/subscriptions", subBody("BUS", lineA)},
		"non-uuid target":     {http.MethodPost, "/api/subscriptions", subBody("LINE", "L1")},
		"two objects":         {http.MethodPost, "/api/subscriptions", subBody("LINE", lineA) + subBody("LINE", lineB)},
		"bad path id put":     {http.MethodPut, "/api/subscriptions/abc", subBody("LINE", lineA)},
		"bad path id delete":  {http.MethodDelete, "/api/subscriptions/abc", ``},
		"prefs missing field": {http.MethodPut, "/api/preferences", `{"notify_delays":true,"notify_cancellations":true,"channel":"IN_APP"}`},
		"prefs bad channel":   {http.MethodPut, "/api/preferences", `{"notify_delays":true,"notify_cancellations":true,"notify_diversions":true,"channel":"SMS"}`},
		"prefs wrong type":    {http.MethodPut, "/api/preferences", `{"notify_delays":"yes","notify_cancellations":true,"notify_diversions":true,"channel":"IN_APP"}`},
		"prefs null channel":  {http.MethodPut, "/api/preferences", `{"notify_delays":true,"notify_cancellations":true,"notify_diversions":true,"channel":null}`},
	}
	for name, c := range cases {
		rec := s.do(c[0], c[1], tok, c[2])
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400 (%s)", name, rec.Code, rec.Body.String())
			continue
		}
		if e := decode[map[string]string](t, rec); e["error"] != "invalid_request" || e["message"] == "" {
			t.Errorf("%s: error body %v", name, e)
		}
	}
	if list := decode[[]map[string]string](t, s.do(http.MethodGet, "/api/subscriptions", tok, "")); len(list) != 0 {
		t.Errorf("rejected requests must not store anything, got %v", list)
	}
}

// SUB-04, FR19: defaults until saved; saved values come back; another passenger keeps defaults.
func TestPreferencesFlow(t *testing.T) {
	s := newTestServer(t, nil)
	tok := passenger(t, alice)

	rec := s.do(http.MethodGet, "/api/preferences", tok, "")
	expect(t, rec, http.StatusOK)
	if p := decode[map[string]any](t, rec); p["is_default"] != true || p["channel"] != "IN_APP" || p["notify_delays"] != true {
		t.Errorf("defaults = %v", p)
	}

	body := `{"notify_delays":false,"notify_cancellations":true,"notify_diversions":false,"channel":"EMAIL"}`
	rec = s.do(http.MethodPut, "/api/preferences", tok, body)
	expect(t, rec, http.StatusOK)
	want := map[string]any{"notify_delays": false, "notify_cancellations": true, "notify_diversions": false, "channel": "EMAIL", "is_default": false}
	for _, got := range []map[string]any{decode[map[string]any](t, rec), decode[map[string]any](t, s.do(http.MethodGet, "/api/preferences", tok, ""))} {
		for k, v := range want {
			if got[k] != v {
				t.Errorf("%s = %v, want %v (body %v)", k, got[k], v, got)
			}
		}
	}
	if p := decode[map[string]any](t, s.do(http.MethodGet, "/api/preferences", passenger(t, bob), "")); p["is_default"] != true {
		t.Errorf("bob = %v, want defaults", p)
	}
}

// SUB-03, AGENTS.md section 4.6: 20 identical concurrent creates → one 201, the rest 200, one id.
func TestConcurrentCreate(t *testing.T) {
	s := newTestServer(t, nil)
	tok := passenger(t, alice)
	const workers = 20
	codes := make([]int, workers)
	ids := make([]string, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			rec := s.do(http.MethodPost, "/api/subscriptions", tok, subBody("TRIP_INSTANCE", lineA))
			codes[i] = rec.Code
			var body map[string]string
			_ = json.Unmarshal(rec.Body.Bytes(), &body)
			ids[i] = body["id"]
		}(i)
	}
	wg.Wait()
	created := 0
	for i := range codes {
		switch codes[i] {
		case http.StatusCreated:
			created++
		case http.StatusOK:
		default:
			t.Fatalf("worker %d: status %d", i, codes[i])
		}
		if ids[i] != ids[0] {
			t.Errorf("worker %d id %s, want %s", i, ids[i], ids[0])
		}
	}
	if created != 1 {
		t.Errorf("%d creates answered 201, want 1", created)
	}
}

// SUB-06, NFR7: /health is public, reports the broker state, and answers 503 without a database.
func TestHealth(t *testing.T) {
	s := newTestServer(t, func() string { return consumer.StateConnected })
	rec := s.do(http.MethodGet, "/health", "", "")
	expect(t, rec, http.StatusOK)
	h := decode[map[string]any](t, rec)
	if h["status"] != "ok" || h["broker"] != "connected" || h["pending_notifications"] != 0.0 || h["failed_deliveries"] != 0.0 {
		t.Errorf("health = %v", h)
	}
	if _, ok := h["dlq_messages"]; ok {
		t.Errorf("dlq_messages must be omitted when unknown: %v", h)
	}
	s.store.Close()
	expect(t, s.do(http.MethodGet, "/health", "", ""), http.StatusServiceUnavailable)
}

// EV-05 (spec 011), NFR1: with the broker unreachable the consumer keeps retrying in the
// background; /health still answers 200 and the API keeps working.
func TestServiceWorksWhileBrokerIsDown(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	cfg := consumer.DefaultConfig("amqp://guest:guest@127.0.0.1:1/")
	cfg.DialTimeout = 200 * time.Millisecond
	c := consumer.New(cfg, consumer.LogHandler(logger), logger)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	go c.Run(ctx)
	time.Sleep(300 * time.Millisecond)

	s := newTestServer(t, c.State)
	rec := s.do(http.MethodGet, "/health", "", "")
	expect(t, rec, http.StatusOK)
	if h := decode[map[string]any](t, rec); h["broker"] != consumer.StateDisconnected {
		t.Errorf("health = %v", h)
	}
	expect(t, s.do(http.MethodPost, "/api/subscriptions", passenger(t, alice), subBody("LINE", lineA)), http.StatusCreated)
}

// MAT-06: GET /api/notifications returns only the caller's notifications, newest first.
func TestListNotifications(t *testing.T) {
	s := newTestServer(t, nil)
	mk := func(id, user, typ string, at time.Time) domain.Notification {
		return domain.Notification{ID: id, UserID: user, DisruptionID: lineA, Title: "Trip delayed", Message: "m",
			DeduplicationKey: domain.DeduplicationKey(user, lineA, typ), Channel: domain.ChannelInApp,
			Status: domain.StatusSent, CreatedAt: at.UTC().Format("2006-01-02T15:04:05Z")}
	}
	_, _, err := s.store.SaveEventNotifications(context.Background(), "e1", "TripDelayed", now, []domain.Notification{
		mk("n1", alice, domain.NotificationDelay, now), mk("n2", alice, domain.NotificationResolved, now.Add(time.Hour)),
		mk("n3", bob, domain.NotificationDelay, now)})
	if err != nil {
		t.Fatal(err)
	}
	rec := s.do(http.MethodGet, "/api/notifications", passenger(t, alice), "")
	expect(t, rec, http.StatusOK)
	list := decode[[]map[string]string](t, rec)
	if len(list) != 2 || list[0]["id"] != "n2" || list[1]["id"] != "n1" {
		t.Fatalf("list = %v", list)
	}
	if _, leaked := list[0]["user_id"]; leaked {
		t.Error("user_id must not be returned")
	}
	if list[0]["title"] != "Trip delayed" || list[0]["status"] != "SENT" || list[0]["channel"] != "IN_APP" {
		t.Errorf("fields: %v", list[0])
	}
	// Spec 015 WN-01: the type comes from the deduplication key.
	if list[0]["type"] != domain.NotificationResolved || list[1]["type"] != domain.NotificationDelay {
		t.Errorf("types: %q, %q", list[0]["type"], list[1]["type"])
	}
	if empty := decode[[]map[string]string](t, s.do(http.MethodGet, "/api/notifications", passenger(t, "0d1e2f3a-4b5c-4d6e-8f7a-8b9c0d1e2f3a"), "")); len(empty) != 0 {
		t.Errorf("other user sees %v", empty)
	}
	expect(t, s.do(http.MethodGet, "/api/notifications", "", ""), http.StatusUnauthorized)
	expect(t, s.do(http.MethodGet, "/api/notifications", token(t, alice, RoleStaff, now.Add(time.Hour), secret), ""), http.StatusForbidden)
}

// FT-10: /health shows pending and given-up deliveries and the DLQ depth when known.
func TestHealthCounts(t *testing.T) {
	gin.SetMode(gin.TestMode)
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "n.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	s := &testServer{t: t, store: st, router: NewRouter(st, Config{
		JWTSecret: []byte(secret), Logger: slog.New(slog.NewJSONHandler(io.Discard, nil)), Now: func() time.Time { return now },
		BrokerState:     func() string { return consumer.StateConnected },
		DeadLetterCount: func() (int, bool) { return 3, true },
	})}
	mk := func(id, user string) domain.Notification {
		return domain.Notification{ID: id, UserID: user, DisruptionID: lineA, Title: "t", Message: "m",
			DeduplicationKey: domain.DeduplicationKey(user, lineA, domain.NotificationDelay), Channel: domain.ChannelEmail,
			Status: domain.StatusPending, CreatedAt: "2026-12-11T08:00:00Z"}
	}
	if _, _, err := st.SaveEventNotifications(context.Background(), "e1", "TripDelayed", now, []domain.Notification{mk("n1", alice), mk("n2", bob)}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < store.MaxDeliveryAttempts; i++ {
		if _, err := st.RecordDeliveryFailure(context.Background(), "n2", "smtp down", now); err != nil {
			t.Fatal(err)
		}
	}
	rec := s.do(http.MethodGet, "/health", "", "")
	expect(t, rec, http.StatusOK)
	h := decode[map[string]any](t, rec)
	if h["pending_notifications"] != 1.0 || h["failed_deliveries"] != 1.0 || h["dlq_messages"] != 3.0 {
		t.Errorf("health = %v", h)
	}
}
