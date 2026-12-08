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

func TestOccupancyConfig(t *testing.T) {
	t.Setenv("DEFAULT_MAX_CAPACITY", "")
	t.Setenv("OCCUPANCY_MEDIUM_PCT", "")
	t.Setenv("OCCUPANCY_FULL_PCT", "")
	c, err := occupancyConfig()
	if err != nil || c.DefaultMaxCapacity != 80 || c.Thresholds.MediumPct != 50 || c.Thresholds.FullPct != 90 {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	t.Setenv("DEFAULT_MAX_CAPACITY", "100")
	t.Setenv("OCCUPANCY_MEDIUM_PCT", "40")
	if c, err = occupancyConfig(); err != nil || c.DefaultMaxCapacity != 100 || c.Thresholds.MediumPct != 40 {
		t.Fatalf("env: %+v %v", c, err)
	}
	t.Setenv("OCCUPANCY_FULL_PCT", "30")
	if _, err = occupancyConfig(); err == nil {
		t.Fatal("medium >= full accepted")
	}
	t.Setenv("OCCUPANCY_MEDIUM_THRESHOLD", "")
	t.Setenv("OCCUPANCY_FULL_THRESHOLD", "")
	for _, invalid := range []string{"x", "0"} {
		t.Setenv("DEFAULT_MAX_CAPACITY", invalid)
		if _, err = occupancyConfig(); err == nil {
			t.Fatalf("invalid capacity %q accepted", invalid)
		}
	}

	t.Setenv("DEFAULT_MAX_CAPACITY", "80")
	t.Setenv("OCCUPANCY_MEDIUM_PCT", "")
	t.Setenv("OCCUPANCY_FULL_PCT", "")
	t.Setenv("OCCUPANCY_MEDIUM_THRESHOLD", "35")
	t.Setenv("OCCUPANCY_FULL_THRESHOLD", "85")
	if c, err = occupancyConfig(); err != nil || c.Thresholds.MediumPct != 35 || c.Thresholds.FullPct != 85 {
		t.Fatalf("threshold env vars: %+v %v", c, err)
	}
}
