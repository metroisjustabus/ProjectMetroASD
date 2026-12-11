package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
	"golang.org/x/crypto/bcrypt"
)

const (
	testOrigin   = "https://metro.example.test"
	testSecret   = "auth-integration-fixture-secret-only"
	testPassword = "a local test password"
	testBuyer    = "passenger@example.test"
	testStaff    = "staff@example.test"
)

type authFixture struct {
	dbPath string
	router *gin.Engine
	db     *store.Store
	clock  time.Time
	cookie *http.Cookie
	auth   *Auth
}

func setupAuth(t *testing.T, upstream string) *authFixture {
	t.Helper()
	return setupAuthWith(t, AuthSettings{TicketingURL: upstream})
}

func setupAuthWith(t *testing.T, settings AuthSettings) *authFixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	dbPath := filepath.Join(t.TempDir(), "auth.db")
	db, err := store.Open(context.Background(), dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	f := &authFixture{dbPath: dbPath, db: db, clock: time.Now().Truncate(time.Second), router: gin.New()}
	settings.WebOrigin, settings.JWTSecret = testOrigin, testSecret
	auth, err := NewAuth(db, settings, func() time.Time { return f.clock })
	if err != nil {
		t.Fatal(err)
	}
	if err := auth.ProvisionStaff(context.Background(), testStaff, testPassword); err != nil {
		t.Fatal(err)
	}
	if err := f.router.SetTrustedProxies(nil); err != nil {
		t.Fatal(err)
	}
	auth.Register(f.router.Group("/api"))
	f.auth = auth
	return f
}

func (f *authFixture) request(t *testing.T, method, path string, body any, headers map[string]string, status int) *httptest.ResponseRecorder {
	t.Helper()
	var raw []byte
	if body != nil {
		var err error
		raw, err = json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
	}
	r := httptest.NewRequest(method, testOrigin+path, bytes.NewReader(raw))
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	if f.cookie != nil {
		r.AddCookie(f.cookie)
	}
	for name, value := range headers {
		r.Header.Set(name, value)
	}
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s %s: got %d %s, want %d", method, path, w.Code, w.Body, status)
	}
	if cookies := w.Result().Cookies(); len(cookies) > 0 {
		f.cookie = cookies[0]
	}
	return w
}

func authFields(email, password string) map[string]string {
	return map[string]string{"email": email, "password": password}
}

func csrfHeaders(token string) map[string]string {
	return map[string]string{"Origin": testOrigin, "X-CSRF-Token": token}
}

func (f *authFixture) token(t *testing.T) string {
	t.Helper()
	w := f.request(t, "GET", "/api/auth/csrf", nil, nil, 200)
	var data map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil || data["csrf_token"] == "" {
		t.Fatalf("bad CSRF response: %s (%v)", w.Body, err)
	}
	return data["csrf_token"]
}

func (f *authFixture) login(t *testing.T, email string) *httptest.ResponseRecorder {
	t.Helper()
	token := f.token(t)
	return f.request(t, "POST", "/api/auth/login", authFields(email, testPassword), csrfHeaders(token), 200)
}

func TestAuthCSRFAndSessionLifecycle(t *testing.T) {
	f := setupAuth(t, "")
	token := f.token(t)
	pre := f.cookie.Value
	f.cookie = nil
	otherToken := f.token(t)
	f.cookie.Value = pre
	fields := authFields(testBuyer, testPassword)
	for _, headers := range []map[string]string{
		nil, {"Origin": testOrigin}, {"X-CSRF-Token": token},
		{"Origin": "https://other.example.test", "X-CSRF-Token": token}, csrfHeaders(otherToken), csrfHeaders("invalid"),
	} {
		f.request(t, "POST", "/api/auth/signup", fields, headers, 403)
	}
	if _, err := f.db.UserByEmail(context.Background(), testBuyer); err != store.ErrNotFound {
		t.Fatalf("rejected registration created an account: %v", err)
	}
	f.request(t, "POST", "/api/auth/signup", fields, csrfHeaders(token), 200)
	account, err := f.db.UserByEmail(context.Background(), testBuyer)
	if err != nil || account.Role != store.RolePassenger || bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(testPassword)) != nil {
		t.Fatal("account was not saved with the expected role and bcrypt hash")
	}
	f.request(t, "POST", "/api/auth/signup", authFields(strings.ToUpper(testBuyer), "a different local password"), csrfHeaders(token), 200)
	same, err := f.db.UserByEmail(context.Background(), testBuyer)
	if err != nil || account.ID != same.ID || account.PasswordHash != same.PasswordHash {
		t.Fatal("duplicate registration overwrote the account")
	}

	login := f.login(t, strings.ToUpper(testBuyer))
	if login.Header().Get("Cache-Control") != "no-store" || strings.Contains(login.Body.String(), "token") {
		t.Fatalf("unexpected login response: %s", login.Body)
	}
	session := f.cookie
	if session.Name != sessionCookie || !session.Secure || !session.HttpOnly ||
		session.SameSite != http.SameSiteLaxMode || session.Domain != "" || session.Path != "/" || session.Value == pre {
		t.Fatal("login did not set a new secure host-only session cookie")
	}
	if _, err := f.db.AuthSession(context.Background(), sessionHash(pre)); err != store.ErrNotFound {
		t.Fatalf("pre-session was left active: %v", err)
	}
	f.request(t, "GET", "/api/auth/session", nil, nil, 200)
	f.request(t, "POST", "/api/auth/logout", nil, csrfHeaders(token), 403)
	f.request(t, "POST", "/api/auth/logout", nil, csrfHeaders(f.token(t)), 204)
	f.cookie = session
	f.request(t, "GET", "/api/auth/session", nil, nil, 401)
}

func TestAuthValidationAndLimits(t *testing.T) {
	f := setupAuth(t, "")
	headers := csrfHeaders(f.token(t))
	for _, input := range []map[string]string{
		{"email": testBuyer, "password": testPassword, "role": "STAFF"},
		authFields(testBuyer, "short"), authFields(testBuyer, strings.Repeat("ã", 37)),
	} {
		f.request(t, "POST", "/api/auth/signup", input, headers, 400)
	}
	known := f.request(t, "POST", "/api/auth/login", authFields(testStaff, "incorrect password"), headers, 401)
	unknown := f.request(t, "POST", "/api/auth/login", authFields("unknown@example.test", "incorrect password"), headers, 401)
	if known.Body.String() != unknown.Body.String() {
		t.Fatal("login response identifies existing accounts")
	}
	// Spec 038, LA-01: each failure says how many attempts are left; the first one above left 4.
	if left := limitBody(t, known)["attempts_left"]; left != float64(4) {
		t.Fatalf("first failure attempts_left = %v, want 4", left)
	}
	for want := 3; want >= 0; want-- {
		body := limitBody(t, f.request(t, "POST", "/api/auth/login", authFields(testStaff, "incorrect password"), headers, 401))
		if body["attempts_left"] != float64(want) {
			t.Fatalf("attempts_left = %v, want %d", body["attempts_left"], want)
		}
		// LA-03: the failure that uses the last attempt already says how long the block lasts.
		_, hasRetry := body["retry_after_seconds"]
		if hasRetry != (want == 0) {
			t.Fatalf("attempts_left %d: retry_after_seconds present = %v", want, hasRetry)
		}
	}
	blocked := f.request(t, "POST", "/api/auth/login", authFields(testStaff, testPassword), headers, 429)
	retryAfter := blocked.Header().Get("Retry-After")
	if retryAfter == "" {
		t.Fatal("rate limiting omitted Retry-After")
	}
	// LA-03: the body repeats Retry-After, within the 15-minute window.
	seconds := limitBody(t, blocked)["retry_after_seconds"]
	if fmt.Sprint(seconds) != retryAfter || seconds.(float64) < 1 || seconds.(float64) > 900 {
		t.Fatalf("retry_after_seconds = %v, Retry-After = %q", seconds, retryAfter)
	}
}

func limitBody(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body
}

func TestAuthSessionExpiry(t *testing.T) {
	t.Run("idle", func(t *testing.T) {
		f := setupAuth(t, "")
		f.login(t, testStaff)
		f.clock = f.clock.Add(idleLifetime)
		f.request(t, "GET", "/api/auth/session", nil, nil, 401)
	})
	t.Run("absolute", func(t *testing.T) {
		f := setupAuth(t, "")
		f.login(t, testStaff)
		for elapsed := 20 * time.Minute; elapsed < sessionExpiry; elapsed += 20 * time.Minute {
			f.clock = f.clock.Add(20 * time.Minute)
			f.request(t, "GET", "/api/auth/session", nil, nil, 200)
		}
		f.clock = f.clock.Add(20 * time.Minute)
		f.request(t, "GET", "/api/auth/session", nil, nil, 401)
	})
}

func TestTicketingForwardingChecksSessionAndCSRF(t *testing.T) {
	var calls atomic.Int64
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Cookie") != "" || r.Header.Get("X-CSRF-Token") != "" {
			t.Error("browser secrets were forwarded to Ticketing")
		}
		claims := jwt.MapClaims{}
		raw := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		token, err := jwt.ParseWithClaims(raw, claims, func(*jwt.Token) (any, error) {
			return []byte(testSecret), nil
		}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
		subject, _ := claims.GetSubject()
		if err != nil || !token.Valid || subject == "" || claims["role"] != "PASSENGER" {
			t.Errorf("invalid Ticketing service claims: %v", err)
		}
		if r.Method != "POST" || r.URL.Path != "/api/tickets" || r.Header.Get("Idempotency-Key") != "purchase-test" {
			t.Error("the purchase route or idempotency key was changed")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`{"id":"ticket-1"}`))
	}))
	t.Cleanup(upstream.Close)
	f := setupAuth(t, upstream.URL)
	token := f.token(t)
	f.request(t, "POST", "/api/auth/signup", authFields(testBuyer, testPassword), csrfHeaders(token), 200)
	f.login(t, testBuyer)
	path := "/api/ticketing/tickets"
	body := map[string]string{"ticket_type_id": "ticket-type-1"}
	f.clock = f.clock.Add(5 * time.Minute)
	f.request(t, "POST", path, body, csrfHeaders(token), 403)
	if calls.Load() != 0 {
		t.Fatal("unauthorized requests were forwarded")
	}
	stored, err := f.db.AuthSession(context.Background(), sessionHash(f.cookie.Value))
	if err != nil || !stored.LastSeenAt.Equal(f.clock.Add(-5*time.Minute)) {
		t.Fatal("rejected purchase renewed the session")
	}
	headers := csrfHeaders(f.token(t))
	headers["Idempotency-Key"] = "purchase-test"
	reply := f.request(t, "POST", path, body, headers, 201)
	if calls.Load() != 1 || reply.Body.String() != `{"id":"ticket-1"}` {
		t.Fatal("unexpected response from Ticketing")
	}

	f.cookie = nil
	f.request(t, "GET", "/api/ticketing/tickets/me", nil, nil, 401)
	f.login(t, testStaff)
	f.request(t, "GET", "/api/ticketing/tickets/me", nil, nil, 403)
	if calls.Load() != 1 {
		t.Fatal("the passenger wallet was forwarded for a staff account")
	}
}

func TestStaffValidationHistoryUsesTheCoreSession(t *testing.T) {
	var calls atomic.Int64
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != "GET" || r.URL.Path != "/api/validations" || r.URL.Query().Get("ticket_id") != "ticket+1" {
			t.Error("validation history request did not preserve the filter")
		}
		if r.Header.Get("Cookie") != "" {
			t.Error("the session cookie was forwarded to Ticketing")
		}
		claims := jwt.MapClaims{}
		raw := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		token, err := jwt.ParseWithClaims(raw, claims, func(*jwt.Token) (any, error) {
			return []byte(testSecret), nil
		}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
		if err != nil || !token.Valid || claims["role"] != "STAFF" {
			t.Errorf("invalid Staff service token: %v", err)
		}
		_, _ = w.Write([]byte("[]"))
	}))
	t.Cleanup(upstream.Close)
	f := setupAuth(t, upstream.URL)
	path := "/api/ticketing/validations?ticket_id=ticket%2B1"
	f.request(t, "GET", path, nil, nil, 401)
	f.request(t, "POST", "/api/auth/signup", authFields(testBuyer, testPassword), csrfHeaders(f.token(t)), 200)
	f.login(t, testBuyer)
	f.request(t, "GET", path, nil, nil, 403)
	if calls.Load() != 0 {
		t.Fatal("unauthorized requests were forwarded")
	}
	f.request(t, "POST", "/api/auth/logout", nil, csrfHeaders(f.token(t)), 204)
	f.login(t, testStaff)
	if reply := f.request(t, "GET", path, nil, nil, 200); calls.Load() != 1 || reply.Body.String() != "[]" {
		t.Fatal("unexpected validation history response")
	}
}

func TestTicketingRetriesTransientFailureWithOriginalPurchase(t *testing.T) {
	var calls atomic.Int64
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var order map[string]string
		err := json.NewDecoder(r.Body).Decode(&order)
		if err != nil || order["ticket_type_id"] != "fixture" || r.Header.Get("Idempotency-Key") != "original-key" {
			t.Error("attempt did not preserve the purchase body and key")
		}
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
		calls.Add(1)
	}))
	t.Cleanup(upstream.Close)
	f := setupAuth(t, upstream.URL)
	token := f.token(t)
	f.request(t, "POST", "/api/auth/signup", authFields(testBuyer, testPassword), csrfHeaders(token), 200)
	f.login(t, testBuyer)
	headers := csrfHeaders(f.token(t))
	headers["Idempotency-Key"] = "original-key"
	f.request(t, "POST", "/api/ticketing/tickets", map[string]string{"ticket_type_id": "fixture"}, headers, 503)
	if calls.Load() != 2 {
		t.Fatalf("got %d upstream calls, want 2", calls.Load())
	}
}

func TestStaffValidationProxy(t *testing.T) {
	const ticket = "a527e1a5-1672-4c1e-9222-c3f510d9024e"
	var calls, replyStatus atomic.Int64
	replyStatus.Store(201)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		claims := jwt.MapClaims{}
		raw := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		token, err := jwt.ParseWithClaims(raw, claims, func(*jwt.Token) (any, error) { return []byte(testSecret), nil })
		var body map[string]string
		if err != nil || !token.Valid || claims["role"] != "STAFF" || r.Header.Get("Cookie") != "" ||
			r.Header.Get("X-CSRF-Token") != "" || r.Header.Get("Idempotency-Key") != "validation-fixture" ||
			r.Method != "POST" || r.URL.Path != "/api/validations" ||
			json.NewDecoder(r.Body).Decode(&body) != nil || body["ticket_id"] != ticket || body["trip_instance_id"] != "trip-fixture" {
			t.Error("invalid validation forwarding")
		}
		w.WriteHeader(int(replyStatus.Load()))
		_, _ = w.Write([]byte(`{"id":"validation-fixture"}`))
	}))
	defer upstream.Close()
	f := setupAuth(t, upstream.URL)
	path := "/api/ticketing/validations"
	body := map[string]string{"ticket_id": ticket, "trip_instance_id": "trip-fixture"}
	f.request(t, "POST", path, body, nil, 401)
	f.request(t, "POST", "/api/auth/signup", authFields(testBuyer, testPassword), csrfHeaders(f.token(t)), 200)
	f.login(t, testBuyer)
	f.request(t, "POST", path, body, csrfHeaders(f.token(t)), 403)
	f.request(t, "POST", "/api/auth/logout", nil, csrfHeaders(f.token(t)), 204)
	f.login(t, testStaff)
	f.request(t, "POST", path, body, nil, 403)
	headers := csrfHeaders(f.token(t))
	f.request(t, "POST", path, body, headers, 400)
	headers["Idempotency-Key"] = strings.Repeat("x", 129)
	f.request(t, "POST", path, body, headers, 400)
	headers["Idempotency-Key"] = "validation-fixture"
	f.request(t, "POST", path, map[string]string{"ticket_id": "invalid", "trip_instance_id": "trip-fixture"}, headers, 400)
	f.request(t, "POST", path, map[string]string{"ticket_id": ticket}, headers, 400)
	if calls.Load() != 0 {
		t.Fatal("invalid requests forwarded")
	}
	for _, status := range []int64{201, 200, 400, 404, 409, 422, 503} {
		replyStatus.Store(status)
		f.request(t, "POST", path, body, headers, int(status))
	}
	if calls.Load() != 8 {
		t.Fatalf("expected one retry on 503; got %d calls", calls.Load())
	}
}
