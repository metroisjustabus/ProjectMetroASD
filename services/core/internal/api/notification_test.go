package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

type forwarded struct {
	Method, Path, Body, Subject, Role string
}

// notificationUpstream answers like Notification and records what the Core forwarded.
func notificationUpstream(t *testing.T, status *int) (*httptest.Server, func() []forwarded) {
	t.Helper()
	var mu sync.Mutex
	var seen []forwarded
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Cookie") != "" || r.Header.Get("X-CSRF-Token") != "" {
			t.Error("browser secrets were forwarded to Notification")
		}
		claims := jwt.MapClaims{}
		raw := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		_, err := jwt.ParseWithClaims(raw, claims, func(*jwt.Token) (any, error) { return []byte(testSecret), nil },
			jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
		if err != nil {
			t.Errorf("invalid service token: %v", err)
		}
		body, _ := io.ReadAll(r.Body)
		subject, _ := claims.GetSubject()
		mu.Lock()
		seen = append(seen, forwarded{r.Method, r.URL.Path, string(body), subject, claims["role"].(string)})
		mu.Unlock()
		switch {
		case *status != 0:
			w.WriteHeader(*status)
		case r.Method == http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write(body)
		default:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[]`))
		}
	}))
	t.Cleanup(server.Close)
	return server, func() []forwarded {
		mu.Lock()
		defer mu.Unlock()
		out := seen
		seen = nil
		return out
	}
}

// Spec 029: NP-01, NP-02, NP-08.
func TestNotificationProxyForPassengers(t *testing.T) {
	status := 0
	upstream, calls := notificationUpstream(t, &status)
	f := setupAuthWith(t, AuthSettings{NotificationURL: upstream.URL})
	target := map[string]string{"target_type": "LINE", "target_id": "4b0f0f3e-6f39-4e55-9d10-8f0d6a3d3f11"}

	f.request(t, "GET", "/api/notification/subscriptions", nil, nil, http.StatusUnauthorized)
	f.login(t, testStaff)
	f.request(t, "GET", "/api/notification/subscriptions", nil, nil, http.StatusForbidden)
	f.cookie = nil
	f.request(t, "POST", "/api/auth/signup", authFields(testBuyer, testPassword), csrfHeaders(f.token(t)), http.StatusOK)
	f.login(t, testBuyer)
	headers := csrfHeaders(f.token(t))
	if got := calls(); len(got) != 0 {
		t.Fatalf("rejected requests reached Notification: %+v", got)
	}

	f.request(t, "GET", "/api/notification/subscriptions", nil, nil, http.StatusOK)
	f.request(t, "GET", "/api/notification/notifications", nil, nil, http.StatusOK)
	f.request(t, "POST", "/api/notification/subscriptions", target, map[string]string{"Origin": testOrigin}, http.StatusForbidden)
	// The user id never comes from the body: an extra field is refused before forwarding.
	f.request(t, "POST", "/api/notification/subscriptions", map[string]string{"target_type": "LINE", "target_id": "x", "user_id": "someone"}, headers, http.StatusBadRequest)
	created := f.request(t, "POST", "/api/notification/subscriptions", target, headers, http.StatusCreated)
	var echoed map[string]string
	if err := json.Unmarshal(created.Body.Bytes(), &echoed); err != nil || echoed["target_type"] != "LINE" {
		t.Fatalf("created answer: %s", created.Body.String())
	}
	f.request(t, "DELETE", "/api/notification/subscriptions/0b8ad4a5-12c4-4ba5-9d0c-6f6b5a2fd4f0", nil, headers, http.StatusNoContent)
	f.request(t, "PUT", "/api/notification/preferences",
		map[string]any{"notify_delays": true, "notify_cancellations": false, "notify_diversions": true, "channel": "EMAIL"}, headers, http.StatusOK)

	got := calls()
	want := []forwarded{
		{"GET", "/api/subscriptions", "", "", "PASSENGER"},
		{"GET", "/api/notifications", "", "", "PASSENGER"},
		{"POST", "/api/subscriptions", `{"target_type":"LINE","target_id":"4b0f0f3e-6f39-4e55-9d10-8f0d6a3d3f11"}`, "", "PASSENGER"},
		{"DELETE", "/api/subscriptions/0b8ad4a5-12c4-4ba5-9d0c-6f6b5a2fd4f0", "", "", "PASSENGER"},
		{"PUT", "/api/preferences", `{"notify_delays":true,"notify_cancellations":false,"notify_diversions":true,"channel":"EMAIL"}`, "", "PASSENGER"},
	}
	if len(got) != len(want) {
		t.Fatalf("forwarded %d requests: %+v", len(got), got)
	}
	for i := range want {
		if got[i].Subject == "" {
			t.Fatalf("request %d has no subject", i)
		}
		got[i].Subject = ""
		if got[i] != want[i] {
			t.Fatalf("request %d: got %+v, want %+v", i, got[i], want[i])
		}
	}

	// NP-02 / NFR1: Notification failing answers 503; network reads keep working.
	status = http.StatusInternalServerError
	w := f.request(t, "GET", "/api/notification/preferences", nil, nil, http.StatusServiceUnavailable)
	if !strings.Contains(w.Body.String(), "notification_unavailable") {
		t.Fatalf("unavailable answer: %s", w.Body.String())
	}
}

func TestNotificationProxyWithoutURLAnswersUnavailable(t *testing.T) {
	f := setupAuth(t, "")
	f.request(t, "POST", "/api/auth/signup", authFields(testBuyer, testPassword), csrfHeaders(f.token(t)), http.StatusOK)
	f.login(t, testBuyer)
	f.request(t, "GET", "/api/notification/subscriptions", nil, nil, http.StatusServiceUnavailable)
	f.request(t, "GET", "/api/ticketing/tickets/me", nil, nil, http.StatusServiceUnavailable)
}
