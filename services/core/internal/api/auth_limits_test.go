package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// csrfFrom asks for a new pre-session as Caddy would forward it: peer is the direct connection and
// forwarded the X-Forwarded-For value.
func (f *authFixture) csrfFrom(peer, forwarded string) int {
	request := httptest.NewRequest(http.MethodGet, "/api/auth/csrf", nil)
	request.RemoteAddr = peer + ":40000"
	if forwarded != "" {
		request.Header.Set("X-Forwarded-For", forwarded)
	}
	recorder := httptest.NewRecorder()
	f.router.ServeHTTP(recorder, request)
	return recorder.Code
}

func exhaust(t *testing.T, f *authFixture, peer, forwarded string) {
	t.Helper()
	for i := range 30 {
		if got := f.csrfFrom(peer, forwarded); got != http.StatusOK {
			t.Fatalf("request %d = %d, want 200", i+1, got)
		}
	}
	if got := f.csrfFrom(peer, forwarded); got != http.StatusTooManyRequests {
		t.Fatalf("request over the limit = %d, want 429", got)
	}
}

// Spec 031, SEC-01: behind the proxy each client has its own limit, so one client cannot lock
// everyone else out of sign-in.
func TestLimitsAreSeparatePerClientBehindTheProxy(t *testing.T) {
	f := setupAuth(t, "")
	if err := f.router.SetTrustedProxies([]string{"172.16.0.0/12"}); err != nil {
		t.Fatal(err)
	}
	const caddy = "172.22.0.7"
	exhaust(t, f, caddy, "203.0.113.5")
	if got := f.csrfFrom(caddy, "198.51.100.9"); got != http.StatusOK {
		t.Errorf("another client behind the proxy = %d, want 200", got)
	}
}

// A client that is not the proxy cannot choose its own address.
func TestLimitsIgnoreForwardedHeaderFromUntrustedPeer(t *testing.T) {
	f := setupAuth(t, "")
	if err := f.router.SetTrustedProxies([]string{"172.16.0.0/12"}); err != nil {
		t.Fatal(err)
	}
	exhaust(t, f, "203.0.113.5", "")
	if got := f.csrfFrom("203.0.113.5", "198.51.100.9"); got != http.StatusTooManyRequests {
		t.Errorf("spoofed X-Forwarded-For = %d, want 429", got)
	}
}

// IPv6 addresses of the same /64 belong to one client.
func TestLimitsGroupIPv6ByNetwork(t *testing.T) {
	f := setupAuth(t, "")
	if err := f.router.SetTrustedProxies([]string{"172.16.0.0/12"}); err != nil {
		t.Fatal(err)
	}
	const caddy = "172.22.0.7"
	exhaust(t, f, caddy, "2001:db8:1:1::1")
	if got := f.csrfFrom(caddy, "2001:db8:1:1:ffff::2"); got != http.StatusTooManyRequests {
		t.Errorf("same /64 = %d, want 429", got)
	}
	if got := f.csrfFrom(caddy, "2001:db8:1:2::1"); got != http.StatusOK {
		t.Errorf("another /64 = %d, want 200", got)
	}
}

// SEC-06: a caller cannot inflate logs and responses with a huge X-Request-ID.
func TestRequestIDLengthIsBounded(t *testing.T) {
	f := setupAuth(t, "")
	f.router.GET("/request-id", RequestIDMiddleware())
	for _, test := range []struct {
		sent string
		kept bool
	}{{"trace-42", true}, {strings.Repeat("x", maxRequestID+1), false}} {
		request := httptest.NewRequest(http.MethodGet, "/request-id", nil)
		request.Header.Set("X-Request-ID", test.sent)
		recorder := httptest.NewRecorder()
		f.router.ServeHTTP(recorder, request)
		got := recorder.Header().Get("X-Request-ID")
		if got == "" || (got == test.sent) != test.kept {
			t.Errorf("sent %d characters, got %q", len(test.sent), got)
		}
	}
}
