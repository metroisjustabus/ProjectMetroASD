package main

import (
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
