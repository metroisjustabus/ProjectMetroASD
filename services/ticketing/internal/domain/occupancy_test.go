package domain

import "testing"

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

	if cur, st := Occupancy(5, 0, 0, DefaultThresholds); cur != 0 || st != "UNAVAILABLE" {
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

func TestStaffCapacityDoesNotOverflow(t *testing.T) {
	max := int(^uint(0) >> 1)
	n, status := Occupancy(1, max, max, DefaultThresholds)
	if n != max || status != OccupancyFull {
		t.Fatalf("max adjustment got %d %s", n, status)
	}
	n, status = Occupancy(1, 0, max, DefaultThresholds)
	if n != 1 || status != OccupancyLow {
		t.Fatalf("large capacity got %d %s", n, status)
	}
}
