package domain

import "testing"

func TestCalculateOccupancyDefaultThresholds(t *testing.T) {
	thresholds := DefaultOccupancyThresholds()

	tests := []struct {
		name           string
		occupancy      int
		maxCapacity    int
		wantPercentage int
		wantStatus     CapacityStatus
	}{
		{
			name:           "empty trip (0%)",
			occupancy:      0,
			maxCapacity:    100,
			wantPercentage: 0,
			wantStatus:     CapacityLow,
		},
		{
			name:           "upper bound of LOW (49%)",
			occupancy:      49,
			maxCapacity:    100,
			wantPercentage: 49,
			wantStatus:     CapacityLow,
		},
		{
			name:           "fractional below 50% stays LOW (49.5%)",
			occupancy:      99,
			maxCapacity:    200,
			wantPercentage: 49,
			wantStatus:     CapacityLow,
		},
		{
			name:           "lower bound of MEDIUM (50%)",
			occupancy:      50,
			maxCapacity:    100,
			wantPercentage: 50,
			wantStatus:     CapacityMedium,
		},
		{
			name:           "upper bound of MEDIUM (89%)",
			occupancy:      89,
			maxCapacity:    100,
			wantPercentage: 89,
			wantStatus:     CapacityMedium,
		},
		{
			name:           "fractional below 90% stays MEDIUM (89.5%)",
			occupancy:      179,
			maxCapacity:    200,
			wantPercentage: 89,
			wantStatus:     CapacityMedium,
		},
		{
			name:           "lower bound of FULL (90%)",
			occupancy:      90,
			maxCapacity:    100,
			wantPercentage: 90,
			wantStatus:     CapacityFull,
		},
		{
			name:           "design example 46 of 50 (92%)",
			occupancy:      46,
			maxCapacity:    50,
			wantPercentage: 92,
			wantStatus:     CapacityFull,
		},
		{
			name:           "at capacity (100%)",
			occupancy:      100,
			maxCapacity:    100,
			wantPercentage: 100,
			wantStatus:     CapacityFull,
		},
		{
			name:           "over capacity (>100%)",
			occupancy:      55,
			maxCapacity:    50,
			wantPercentage: 110,
			wantStatus:     CapacityFull,
		},
		{
			name:           "zero capacity guard with zero occupancy",
			occupancy:      0,
			maxCapacity:    0,
			wantPercentage: 0,
			wantStatus:     CapacityUnavailable,
		},
		{
			name:           "zero capacity guard with positive occupancy",
			occupancy:      12,
			maxCapacity:    0,
			wantPercentage: 0,
			wantStatus:     CapacityUnavailable,
		},
		{
			name:           "negative capacity guard",
			occupancy:      10,
			maxCapacity:    -5,
			wantPercentage: 0,
			wantStatus:     CapacityUnavailable,
		},
		{
			name:           "negative occupancy clamped to zero",
			occupancy:      -3,
			maxCapacity:    50,
			wantPercentage: 0,
			wantStatus:     CapacityLow,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CalculateOccupancy(tc.occupancy, tc.maxCapacity, thresholds)
			if err != nil {
				t.Fatalf("CalculateOccupancy(%d, %d) unexpected error: %v", tc.occupancy, tc.maxCapacity, err)
			}
			if got.OccupancyPercentage != tc.wantPercentage {
				t.Errorf("OccupancyPercentage = %d, want %d", got.OccupancyPercentage, tc.wantPercentage)
			}
			if got.CapacityStatus != tc.wantStatus {
				t.Errorf("CapacityStatus = %q, want %q", got.CapacityStatus, tc.wantStatus)
			}

			statusOnly, err := CalculateCapacityStatus(tc.occupancy, tc.maxCapacity, thresholds)
			if err != nil {
				t.Fatalf("CalculateCapacityStatus(%d, %d) unexpected error: %v", tc.occupancy, tc.maxCapacity, err)
			}
			if statusOnly != tc.wantStatus {
				t.Errorf("CalculateCapacityStatus() = %q, want %q", statusOnly, tc.wantStatus)
			}
		})
	}
}

func TestCalculateOccupancyCustomThresholds(t *testing.T) {
	thresholds := OccupancyThresholds{MediumPercent: 30, FullPercent: 75}

	tests := []struct {
		occupancy  int
		wantStatus CapacityStatus
	}{
		{occupancy: 29, wantStatus: CapacityLow},
		{occupancy: 30, wantStatus: CapacityMedium},
		{occupancy: 74, wantStatus: CapacityMedium},
		{occupancy: 75, wantStatus: CapacityFull},
	}

	for _, tc := range tests {
		got, err := CalculateOccupancy(tc.occupancy, 100, thresholds)
		if err != nil {
			t.Fatalf("CalculateOccupancy(%d, 100) unexpected error: %v", tc.occupancy, err)
		}
		if got.CapacityStatus != tc.wantStatus {
			t.Errorf("occupancy %d%%: got %q, want %q", tc.occupancy, got.CapacityStatus, tc.wantStatus)
		}
	}
}

func TestCalculateOccupancyRejectsInvalidThresholds(t *testing.T) {
	invalid := []OccupancyThresholds{
		{MediumPercent: -1, FullPercent: 90},
		{MediumPercent: 50, FullPercent: 101},
		{MediumPercent: 90, FullPercent: 90},
		{MediumPercent: 95, FullPercent: 80},
	}

	for _, thresholds := range invalid {
		if _, err := CalculateOccupancy(10, 50, thresholds); err == nil {
			t.Errorf("expected error for invalid thresholds %+v, got nil", thresholds)
		}
	}
}

func TestLoadOccupancyThresholdsFromEnv(t *testing.T) {
	t.Run("defaults when env vars unset", func(t *testing.T) {
		t.Setenv(envMediumThreshold, "")
		t.Setenv(envFullThreshold, "")
		t.Setenv(envMediumPct, "")
		t.Setenv(envFullPct, "")

		got, err := LoadOccupancyThresholdsFromEnv()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != DefaultOccupancyThresholds() {
			t.Errorf("got %+v, want %+v", got, DefaultOccupancyThresholds())
		}
	})

	t.Run("custom values from env vars", func(t *testing.T) {
		t.Setenv(envMediumThreshold, "40")
		t.Setenv(envFullThreshold, "85")

		got, err := LoadOccupancyThresholdsFromEnv()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := OccupancyThresholds{MediumPercent: 40, FullPercent: 85}
		if got != want {
			t.Errorf("got %+v, want %+v", got, want)
		}
	})

	t.Run("rejects non-integer medium threshold", func(t *testing.T) {
		t.Setenv(envMediumThreshold, "abc")
		t.Setenv(envFullThreshold, "90")

		if _, err := LoadOccupancyThresholdsFromEnv(); err == nil {
			t.Fatal("expected error for non-integer medium threshold, got nil")
		}
	})

	t.Run("rejects non-integer full threshold", func(t *testing.T) {
		t.Setenv(envMediumThreshold, "50")
		t.Setenv(envFullThreshold, "ninety")

		if _, err := LoadOccupancyThresholdsFromEnv(); err == nil {
			t.Fatal("expected error for non-integer full threshold, got nil")
		}
	})

	t.Run("rejects inverted env thresholds", func(t *testing.T) {
		t.Setenv(envMediumThreshold, "90")
		t.Setenv(envFullThreshold, "50")

		if _, err := LoadOccupancyThresholdsFromEnv(); err == nil {
			t.Fatal("expected error for inverted thresholds, got nil")
		}
	})
}

func TestOccupancyThresholds(t *testing.T) {
	cases := []struct {
		accepted, manual int
		wantCurrent      int
		wantStatus       string
	}{
		{0, 0, 0, OccupancyLow},
		{39, 0, 39, OccupancyLow},
		{40, 0, 40, OccupancyMedium},
		{71, 0, 71, OccupancyMedium},
		{72, 0, 72, OccupancyFull},
		{80, 0, 80, OccupancyFull},
		{90, 0, 80, OccupancyFull},    // clamped above max
		{5, -10, 0, OccupancyLow},     // clamped below 0
		{30, 10, 40, OccupancyMedium}, // manual adjustment counts
	}
	for _, c := range cases {
		cur, st := Occupancy(c.accepted, c.manual, 80, DefaultThresholds)
		if cur != c.wantCurrent || st != c.wantStatus {
			t.Errorf("accepted=%d manual=%d: got %d %s, want %d %s", c.accepted, c.manual, cur, st, c.wantCurrent, c.wantStatus)
		}
	}

	if cur, st := Occupancy(5, 0, 0, DefaultThresholds); cur != 0 || st != string(CapacityUnavailable) {
		t.Errorf("zero capacity guard: got %d %s, want 0 UNAVAILABLE", cur, st)
	}
}

func TestThresholdsCheck(t *testing.T) {
	if err := DefaultThresholds.Check(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []Thresholds{{0, 90}, {90, 50}, {50, 50}, {50, 101}} {
		if bad.Check() == nil {
			t.Errorf("%+v accepted", bad)
		}
	}
}
