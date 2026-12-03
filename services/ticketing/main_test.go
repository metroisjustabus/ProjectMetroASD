package main

import (
	"testing"
	"time"
)

func TestParseInterval(t *testing.T) {
	for in, want := range map[string]time.Duration{"60": time.Minute, "60s": time.Minute, "2m": 2 * time.Minute} {
		got, err := parseInterval(in)
		if err != nil || got != want {
			t.Fatalf("%q: got %v %v", in, got, err)
		}
	}
	for _, bad := range []string{"", "x", "0", "-5s"} {
		if _, err := parseInterval(bad); err == nil {
			t.Fatalf("%q: want error", bad)
		}
	}
}
