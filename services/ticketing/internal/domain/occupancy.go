package domain

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Occupancy statuses (FR16, AM-07).
const (
	OccupancyLow    = "LOW"
	OccupancyMedium = "MEDIUM"
	OccupancyFull   = "FULL"
)

// CapacityStatus represents the passenger capacity band of a trip instance (FR16, AM-07).
type CapacityStatus string

const (
	CapacityLow         CapacityStatus = "LOW"
	CapacityMedium      CapacityStatus = "MEDIUM"
	CapacityFull        CapacityStatus = "FULL"
	CapacityUnavailable CapacityStatus = "UNAVAILABLE"
)

const (
	// DefaultMediumThreshold is the default occupancy percentage where MEDIUM begins (AM-07).
	DefaultMediumThreshold = 50
	// DefaultFullThreshold is the default occupancy percentage where FULL begins (AM-07).
	DefaultFullThreshold = 90

	envMediumThreshold = "OCCUPANCY_MEDIUM_THRESHOLD"
	envFullThreshold   = "OCCUPANCY_FULL_THRESHOLD"
	envMediumPct       = "OCCUPANCY_MEDIUM_PCT"
	envFullPct         = "OCCUPANCY_FULL_PCT"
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

// OccupancyThresholds configures percentage cutoffs for LOW/MEDIUM/FULL capacity status (FR16.2).
type OccupancyThresholds struct {
	MediumPercent int
	FullPercent   int
}

// DefaultOccupancyThresholds returns the AM-07 defaults (50% medium, 90% full).
func DefaultOccupancyThresholds() OccupancyThresholds {
	return OccupancyThresholds{
		MediumPercent: DefaultMediumThreshold,
		FullPercent:   DefaultFullThreshold,
	}
}

// Validate checks that thresholds form valid ordered percentage bounds in [0, 100].
func (t OccupancyThresholds) Validate() error {
	if t.MediumPercent < 0 || t.MediumPercent > 100 {
		return fmt.Errorf("invalid medium occupancy threshold %d: must be between 0 and 100", t.MediumPercent)
	}
	if t.FullPercent < 0 || t.FullPercent > 100 {
		return fmt.Errorf("invalid full occupancy threshold %d: must be between 0 and 100", t.FullPercent)
	}
	if t.MediumPercent >= t.FullPercent {
		return fmt.Errorf("invalid occupancy thresholds: medium (%d) must be less than full (%d)", t.MediumPercent, t.FullPercent)
	}
	return nil
}

// LoadOccupancyThresholdsFromEnv reads OCCUPANCY_MEDIUM_THRESHOLD / OCCUPANCY_FULL_THRESHOLD
// (falling back to OCCUPANCY_MEDIUM_PCT / OCCUPANCY_FULL_PCT, then AM-07 defaults).
func LoadOccupancyThresholdsFromEnv() (OccupancyThresholds, error) {
	return parseOccupancyThresholds(os.LookupEnv)
}

func parseOccupancyThresholds(lookup func(string) (string, bool)) (OccupancyThresholds, error) {
	thresholds := DefaultOccupancyThresholds()

	if key, raw, ok := lookupFirstNonEmpty(lookup, envMediumThreshold, envMediumPct); ok {
		val, err := strconv.Atoi(raw)
		if err != nil {
			return OccupancyThresholds{}, fmt.Errorf("parse %s: %w", key, err)
		}
		thresholds.MediumPercent = val
	}

	if key, raw, ok := lookupFirstNonEmpty(lookup, envFullThreshold, envFullPct); ok {
		val, err := strconv.Atoi(raw)
		if err != nil {
			return OccupancyThresholds{}, fmt.Errorf("parse %s: %w", key, err)
		}
		thresholds.FullPercent = val
	}

	if err := thresholds.Validate(); err != nil {
		return OccupancyThresholds{}, err
	}
	return thresholds, nil
}

func lookupFirstNonEmpty(lookup func(string) (string, bool), keys ...string) (string, string, bool) {
	for _, key := range keys {
		if raw, ok := lookup(key); ok {
			trimmed := strings.TrimSpace(raw)
			if trimmed != "" {
				return key, trimmed, true
			}
		}
	}
	return "", "", false
}

// OccupancyMetrics holds computed occupancy percentage and capacity status for a trip instance.
type OccupancyMetrics struct {
	CurrentOccupancy    int
	MaxCapacity         int
	OccupancyPercentage int
	CapacityStatus      CapacityStatus
}

// CalculateOccupancy computes the integer occupancy percentage and capacity status (FR16, AM-07).
// When maxCapacity <= 0, it guards against division by zero and returns CapacityUnavailable with 0%.
func CalculateOccupancy(currentOccupancy, maxCapacity int, thresholds OccupancyThresholds) (OccupancyMetrics, error) {
	if err := thresholds.Validate(); err != nil {
		return OccupancyMetrics{}, err
	}

	effectiveOccupancy := max(0, currentOccupancy)
	if maxCapacity <= 0 {
		return OccupancyMetrics{
			CurrentOccupancy:    effectiveOccupancy,
			MaxCapacity:         maxCapacity,
			OccupancyPercentage: 0,
			CapacityStatus:      CapacityUnavailable,
		}, nil
	}

	// Use integer cross-multiplication in classifyOccupancy so fractional percentages like 89.5%
	// stay strictly below 90% instead of rounding prematurely.
	percentage := int((int64(effectiveOccupancy) * 100) / int64(maxCapacity))
	status := classifyOccupancy(effectiveOccupancy, maxCapacity, thresholds)

	return OccupancyMetrics{
		CurrentOccupancy:    effectiveOccupancy,
		MaxCapacity:         maxCapacity,
		OccupancyPercentage: percentage,
		CapacityStatus:      status,
	}, nil
}

// CalculateCapacityStatus computes only the capacity status for the given occupancy and thresholds.
func CalculateCapacityStatus(currentOccupancy, maxCapacity int, thresholds OccupancyThresholds) (CapacityStatus, error) {
	metrics, err := CalculateOccupancy(currentOccupancy, maxCapacity, thresholds)
	if err != nil {
		return "", err
	}
	return metrics.CapacityStatus, nil
}

func classifyOccupancy(currentOccupancy, maxCapacity int, thresholds OccupancyThresholds) CapacityStatus {
	scaledOccupancy := int64(currentOccupancy) * 100
	if scaledOccupancy < int64(thresholds.MediumPercent)*int64(maxCapacity) {
		return CapacityLow
	}
	if scaledOccupancy < int64(thresholds.FullPercent)*int64(maxCapacity) {
		return CapacityMedium
	}
	return CapacityFull
}

// Occupancy computes the stored occupancy of a trip (FR17, AM-06):
// current = clamp(accepted + manual, 0, max) and its status. Integer arithmetic, no rounding.
// When maxCapacity <= 0, it returns 0 and CapacityUnavailable as a zero-capacity guard.
func Occupancy(accepted, manual, maxCapacity int, t Thresholds) (current int, status string) {
	if maxCapacity <= 0 {
		return 0, string(CapacityUnavailable)
	}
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
