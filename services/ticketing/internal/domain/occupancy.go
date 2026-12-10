package domain

import "fmt"

// Occupancy statuses (FR16, AM-07).
const (
	OccupancyLow    = "LOW"
	OccupancyMedium = "MEDIUM"
	OccupancyFull   = "FULL"
)

const (
	// DefaultMediumThreshold is the default occupancy percentage where MEDIUM begins (AM-07).
	DefaultMediumThreshold = 50
	// DefaultFullThreshold is the default occupancy percentage where FULL begins (AM-07).
	DefaultFullThreshold = 90
)

// Thresholds in percent of max capacity: LOW < MediumPct <= MEDIUM < FullPct <= FULL.
type Thresholds struct {
	MediumPct int
	FullPct   int
}

// DefaultThresholds are the AM-07 values (50 % and 90 %).
var DefaultThresholds = Thresholds{MediumPct: DefaultMediumThreshold, FullPct: DefaultFullThreshold}

// Check reports invalid thresholds (0 < medium < full <= 100).
func (t Thresholds) Check() error {
	if t.MediumPct <= 0 || t.MediumPct >= t.FullPct || t.FullPct > 100 {
		return fmt.Errorf("invalid occupancy thresholds %d%%/%d%%: need 0 < medium < full <= 100", t.MediumPct, t.FullPct)
	}
	return nil
}

// Occupancy computes the stored occupancy of a trip (FR17, AM-06):
// current = clamp(accepted + manual, 0, max) and its status. Integer arithmetic, no rounding.
// When maxCapacity <= 0, it returns 0 and UNAVAILABLE as a defensive zero-capacity guard.
func Occupancy(accepted, manual, maxCapacity int, t Thresholds) (current int, status string) {
	if maxCapacity <= 0 {
		return 0, "UNAVAILABLE"
	}
	// FR15/NM-08: Staff-supplied capacity and adjustments may be large; clamp
	// before addition and compare thresholds without overflowing integer products.
	if manual >= 0 && accepted > maxCapacity-manual {
		current = maxCapacity
	} else {
		current = accepted + manual
	}
	if current < 0 {
		current = 0
	}
	if current > maxCapacity {
		current = maxCapacity
	}
	threshold := func(pct int) int {
		return (maxCapacity/100)*pct + ((maxCapacity%100)*pct+99)/100
	}
	switch {
	case current >= threshold(t.FullPct):
		status = OccupancyFull
	case current >= threshold(t.MediumPct):
		status = OccupancyMedium
	default:
		status = OccupancyLow
	}
	return current, status
}
