package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/store"
)

var (
	testSecret = []byte("test-secret")
	testNow    = time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
)

type testEnv struct {
	router http.Handler
	store  *store.Store
	now    time.Time
}

func newEnv(t *testing.T) *testEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.SeedTicketTypes(ctx); err != nil {
		t.Fatal(err)
	}
	env := &testEnv{store: st, now: testNow}
	env.router = NewRouter(st, Config{
		JWTSecret: testSecret,
		Logger:    slog.New(slog.NewJSONHandler(io.Discard, nil)),
		Now:       func() time.Time { return env.now },
	})
	return env
}

func token(t *testing.T, sub, role string, secret []byte, exp time.Time, method jwt.SigningMethod) string {
	t.Helper()
	tk := jwt.NewWithClaims(method, jwt.MapClaims{"sub": sub, "role": role, "exp": exp.Unix()})
	s, err := tk.SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func passenger(t *testing.T, sub string) string {
	return token(t, sub, RolePassenger, testSecret, testNow.Add(time.Hour), jwt.SigningMethodHS256)
}

func (e *testEnv) do(method, path, tok, key, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)
	return w
}

func buyBody(code string) string {
	return `{"ticket_type_id":"` + store.TicketTypeID(code) + `"}`
}

func TestHealth(t *testing.T) {
	e := newEnv(t)
	w := e.do("GET", "/health", "", "", "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"ok"`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w.Header().Get("X-Request-ID") == "" {
		t.Fatal("missing X-Request-ID")
	}
	e.store.Close()
	if w := e.do("GET", "/health", "", "", ""); w.Code != 503 {
		t.Fatalf("closed database: want 503, got %d", w.Code)
	}
}

func TestListTicketTypesIsPublic(t *testing.T) {
	e := newEnv(t)
	w := e.do("GET", "/api/ticket-types", "", "", "")
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	var got []map[string]any
	json.Unmarshal(w.Body.Bytes(), &got)
	if len(got) != 4 || got[0]["code"] != "T1" || got[0]["price_cents"] != float64(150) || got[2]["max_journeys"] != nil {
		t.Fatalf("unexpected catalogue %s", w.Body)
	}
}

func TestAuthentication(t *testing.T) {
	e := newEnv(t)
	cases := []struct {
		name string
		tok  string
		want int
	}{
		{"no token", "", 401},
		{"garbage", "abc", 401},
		{"wrong secret", token(t, "u", RolePassenger, []byte("other"), testNow.Add(time.Hour), jwt.SigningMethodHS256), 401},
		{"expired", token(t, "u", RolePassenger, testSecret, testNow.Add(-time.Minute), jwt.SigningMethodHS256), 401},
		{"unknown role", token(t, "u", "ADMIN", testSecret, testNow.Add(time.Hour), jwt.SigningMethodHS256), 401},
		{"wrong algorithm", token(t, "u", RolePassenger, testSecret, testNow.Add(time.Hour), jwt.SigningMethodHS512), 401},
		{"staff on passenger endpoint", token(t, "u", RoleStaff, testSecret, testNow.Add(time.Hour), jwt.SigningMethodHS256), 403},
		{"passenger", passenger(t, "u"), 200},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if w := e.do("GET", "/api/tickets/me", c.tok, "", ""); w.Code != c.want {
				t.Fatalf("want %d got %d %s", c.want, w.Code, w.Body)
			}
		})
	}
}

func TestPurchaseValidation(t *testing.T) {
	e := newEnv(t)
	tok := passenger(t, "user-a")
	if w := e.do("POST", "/api/tickets", tok, "", buyBody("T1")); w.Code != 400 {
		t.Fatalf("missing key: want 400, got %d", w.Code)
	}
	if w := e.do("POST", "/api/tickets", tok, "k", `{"nope":1}`); w.Code != 400 {
		t.Fatalf("bad body: want 400, got %d", w.Code)
	}
	if w := e.do("POST", "/api/tickets", tok, "k", `{"ticket_type_id":"missing"}`); w.Code != 404 {
		t.Fatalf("unknown type: want 404, got %d", w.Code)
	}
}

func TestPurchaseIdempotentOverHTTP(t *testing.T) {
	e := newEnv(t)
	tok := passenger(t, "user-a")
	first := e.do("POST", "/api/tickets", tok, "key-1", buyBody("T2"))
	if first.Code != 201 {
		t.Fatalf("first: %d %s", first.Code, first.Body)
	}
	second := e.do("POST", "/api/tickets", tok, "key-1", buyBody("T2"))
	if second.Code != 200 || second.Body.String() != first.Body.String() {
		t.Fatalf("replay: %d %s / %s", second.Code, second.Body, first.Body)
	}
	if w := e.do("POST", "/api/tickets", tok, "key-1", buyBody("T1")); w.Code != 409 {
		t.Fatalf("different payload: want 409, got %d", w.Code)
	}
	if w := e.do("POST", "/api/tickets", passenger(t, "user-b"), "key-1", buyBody("T2")); w.Code != 409 {
		t.Fatalf("other user with same key: want 409, got %d", w.Code)
	}
	var tk map[string]any
	json.Unmarshal(first.Body.Bytes(), &tk)
	if tk["price_cents"] != float64(1000) || tk["remaining_journeys"] != float64(10) ||
		tk["status"] != "ACTIVE" || tk["valid_until"] != "2027-01-02T08:00:00Z" {
		t.Fatalf("unexpected ticket %v", tk)
	}
}

func TestMyTicketsOwnershipAndExpiry(t *testing.T) {
	e := newEnv(t)
	a, b := passenger(t, "user-a"), passenger(t, "user-b")
	e.do("POST", "/api/tickets", a, "a1", buyBody("T1"))
	e.do("POST", "/api/tickets", b, "b1", buyBody("T4"))

	var mine []map[string]any
	w := e.do("GET", "/api/tickets/me", a, "", "")
	json.Unmarshal(w.Body.Bytes(), &mine)
	if len(mine) != 1 || mine[0]["ticket_type_code"] != "T1" || mine[0]["remaining_seconds"] != float64(7200) {
		t.Fatalf("user-a sees %s", w.Body)
	}

	e.now = testNow.Add(2 * time.Hour) // valid_until reached, expiry job has not run yet
	w = e.do("GET", "/api/tickets/me", token(t, "user-a", RolePassenger, testSecret, e.now.Add(time.Hour), jwt.SigningMethodHS256), "", "")
	json.Unmarshal(w.Body.Bytes(), &mine)
	if mine[0]["status"] != "EXPIRED" || mine[0]["remaining_seconds"] != float64(0) {
		t.Fatalf("FR12: want EXPIRED on read, got %s", w.Body)
	}
}

// Spec 031, SEC-05: an oversized body is refused instead of being read into memory.
func TestRequestBodyIsBounded(t *testing.T) {
	e := newEnv(t)
	body := `{"ticket_type_id":"` + strings.Repeat("a", maxBodyBytes) + `"}`
	w := e.do(http.MethodPost, "/api/tickets", passenger(t, "user-1"), "big-body", body)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}
