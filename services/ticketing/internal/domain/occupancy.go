package domain

import (
	"fmt"
	"os"
	"strconv"
	"strings"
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
)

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

// LoadOccupancyThresholdsFromEnv reads OCCUPANCY_MEDIUM_THRESHOLD and OCCUPANCY_FULL_THRESHOLD,
// falling back to AM-07 defaults when unset or blank.
func LoadOccupancyThresholdsFromEnv() (OccupancyThresholds, error) {
	return parseOccupancyThresholds(os.LookupEnv)
}

func parseOccupancyThresholds(lookup func(string) (string, bool)) (OccupancyThresholds, error) {
	thresholds := DefaultOccupancyThresholds()

	if raw, ok := lookup(envMediumThreshold); ok && strings.TrimSpace(raw) != "" {
		val, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil {
			return OccupancyThresholds{}, fmt.Errorf("parse %s: %w", envMediumThreshold, err)
		}
		thresholds.MediumPercent = val
	}

	if raw, ok := lookup(envFullThreshold); ok && strings.TrimSpace(raw) != "" {
		val, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil {
			return OccupancyThresholds{}, fmt.Errorf("parse %s: %w", envFullThreshold, err)
		}
		thresholds.FullPercent = val
	}

	if err := thresholds.Validate(); err != nil {
		return OccupancyThresholds{}, err
	}
	return thresholds, nil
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
