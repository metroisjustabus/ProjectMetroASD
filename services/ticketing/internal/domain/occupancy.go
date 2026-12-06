package domain

import "fmt"

// Occupancy statuses (FR16, AM-07).
const (
	OccupancyLow    = "LOW"
	OccupancyMedium = "MEDIUM"
	OccupancyFull   = "FULL"
)

// Thresholds in percent of max capacity: LOW < MediumPct <= MEDIUM < FullPct <= FULL.
type Thresholds struct {
	MediumPct int
	FullPct   int
}

// DefaultThresholds are the AM-07 values (50 % and 90 %).
var DefaultThresholds = Thresholds{MediumPct: 50, FullPct: 90}

// Check reports invalid thresholds (0 < medium < full <= 100).
func (t Thresholds) Check() error {
	if t.MediumPct <= 0 || t.MediumPct >= t.FullPct || t.FullPct > 100 {
		return fmt.Errorf("invalid occupancy thresholds %d%%/%d%%: need 0 < medium < full <= 100", t.MediumPct, t.FullPct)
	}
	return nil
}

// Occupancy computes the stored occupancy of a trip (FR17, AM-06):
// current = clamp(accepted + manual, 0, max) and its status. Integer arithmetic, no rounding.
func Occupancy(accepted, manual, maxCapacity int, t Thresholds) (current int, status string) {
	current = accepted + manual
	if current < 0 {
		current = 0
	}
	if current > maxCapacity {
		current = maxCapacity
	}
	switch {
	case current*100 >= t.FullPct*maxCapacity:
		status = OccupancyFull
	case current*100 >= t.MediumPct*maxCapacity:
		status = OccupancyMedium
	default:
		status = OccupancyLow
	}
	return current, status
}
