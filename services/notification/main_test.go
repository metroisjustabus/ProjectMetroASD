package main

import (
	"io"
	"log/slog"
	"strings"
	"testing"
)

func TestGetenv(t *testing.T) {
	t.Setenv("NOTIFICATION_TEST_VAR", "set")
	if got := getenv("NOTIFICATION_TEST_VAR", "fallback"); got != "set" {
		t.Errorf("getenv = %q, want %q", got, "set")
	}
	if got := getenv("NOTIFICATION_TEST_UNSET", "fallback"); got != "fallback" {
		t.Errorf("getenv = %q, want %q", got, "fallback")
	}
}

// Spec 031, SEC-04: a short key is refused, so forged tokens cannot pass as the Core's.
func TestJWTSecretRefusesShortKeys(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	for _, raw := range []string{"", "change-me-local-only", strings.Repeat("k", minJWTSecret-1)} {
		if got := jwtSecret(raw, logger); got != nil {
			t.Errorf("jwtSecret with %d bytes = %d bytes, want nil", len(raw), len(got))
		}
	}
	valid := strings.Repeat("k", minJWTSecret)
	if got := jwtSecret(valid, logger); string(got) != valid {
		t.Errorf("a %d byte key must be accepted", minJWTSecret)
	}
}
