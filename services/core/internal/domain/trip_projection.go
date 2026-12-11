package domain

import (
	"slices"
	"strings"
	"time"
)

// TripStatus represents the operational state of a dated trip instance (FR5, design.md §2.A).
type TripStatus string

const (
	TripStatusOnTime    TripStatus = "ON_TIME"
	TripStatusDelayed   TripStatus = "DELAYED"
	TripStatusDiverted  TripStatus = "DIVERTED"
	TripStatusCancelled TripStatus = "CANCELLED"
)

// StopStatus represents the projected operational status of a stop on a trip (FR5, design.md §2.A).
type StopStatus string

const (
	StopStatusOnTime           StopStatus = "ON_TIME"
	StopStatusDelayed          StopStatus = "DELAYED"
	StopStatusCancelled        StopStatus = "CANCELLED"
	StopStatusNotServed        StopStatus = "NOT_SERVED"
	StopStatusDivertedFromLine StopStatus = "DIVERTED_FROM_LINE"
)

// DisruptionType identifies the kind of operational disruption (FR6-FR8, Dados_Seed).
type DisruptionType string

const (
	DisruptionTypeDelay        DisruptionType = "DELAY"
	DisruptionTypeCancellation DisruptionType = "CANCELLATION"
	DisruptionTypeDiversion    DisruptionType = "DIVERSION"
)

// DisruptionScope defines the target granularity of a disruption (AM-09).
type DisruptionScope string

const (
	DisruptionScopeLine   DisruptionScope = "LINE"
	DisruptionScopeStop   DisruptionScope = "STOP"
	DisruptionScopeTrip   DisruptionScope = "TRIP"
	DisruptionScopePeriod DisruptionScope = "PERIOD"
)

// DisruptionState tracks the lifecycle state of a disruption (MI-04).
type DisruptionState string

const (
	DisruptionStateActive   DisruptionState = "ACTIVE"
	DisruptionStateResolved DisruptionState = "RESOLVED"
)

// ScheduledStop represents a scheduled stop entry on a dated trip instance (AM-02, AM-10).
type ScheduledStop struct {
	StopID              string
	Name                string
	ScheduledArrivalUTC time.Time
	// EstimatedArrivalUTC allows staff-provided per-stop delay overrides (AM-10).
	EstimatedArrivalUTC *time.Time
	// Completed marks stops already served before an operational change took effect.
	Completed bool
	// NotServed indicates the stop was explicitly marked skipped/not served in stop_schedules.
	NotServed bool
	// ServiceEffect applies to this occurrence, including repeated stops (FR7, FR8).
	ServiceEffect StopStatus
}

// TripInstance represents a dated scheduled trip and its ordered stops (AM-02).
type TripInstance struct {
	MaxCapacity           int
	TripInstanceID        string
	LineID                string
	DelayMinutes          int
	Stops                 []ScheduledStop
	OperationalDisruption *ProjectedDisruption
}

// Disruption represents an operational disruption that may apply to a trip, line, stop, or period (AM-09, MI-04).
type Disruption struct {
	ID               string
	Type             DisruptionType
	Scope            DisruptionScope
	Status           DisruptionState
	LineID           string
	StopID           string
	TripInstanceID   string
	StartTime        time.Time
	EndTime          time.Time
	DelayMinutes     int
	DivertedToLine   string
	SkippedStopIDs   []string
	ReplacementStops []ScheduledStop
	Message          string
}

// ProjectedDisruption summarizes the active disruption projected onto a trip instance (design.md §2.A).
type ProjectedDisruption struct {
	Type           DisruptionType `json:"type"`
	DelayMinutes   *int           `json:"delay_minutes"`
	DivertedToLine *string        `json:"diverted_to_line"`
	Message        string         `json:"message"`
}

// ProjectedStop is a single stop in the projected trip timeline, with timestamps in UTC (FR5.4, MI-09).
type ProjectedStop struct {
	StopID              string     `json:"stop_id"`
	Name                string     `json:"name"`
	ScheduledArrivalUTC time.Time  `json:"scheduled_arrival_utc"`
	EstimatedArrivalUTC *time.Time `json:"estimated_arrival_utc"`
	StopStatus          StopStatus `json:"stop_status"`
	DivertedFromLine    *string    `json:"diverted_from_line,omitempty"`
}

// ProjectedTrip is the full projected view of a dated trip instance and its stops (FR5, design.md §2.A).
type ProjectedTrip struct {
	MaxCapacity    int                  `json:"max_capacity,omitempty"`
	TripInstanceID string               `json:"id"`
	LineID         string               `json:"line_id"`
	Status         TripStatus           `json:"status"`
	Disruption     *ProjectedDisruption `json:"disruption"`
	Stops          []ProjectedStop      `json:"stops"`
}

// ProjectTrip projects active disruptions onto a dated trip instance's ordered stops (FR5, FR6-FR8, AM-09..AM-11).
// All output timestamps are normalized to UTC (FR5.4, MI-09).
func ProjectTrip(trip TripInstance, disruptions []Disruption) ProjectedTrip {
	if trip.OperationalDisruption != nil {
		return projectScheduledTrip(trip)
	}
	active := matchingActiveDisruptions(trip, disruptions)
	primary := selectPrimaryDisruption(active)

	if primary == nil {
		return projectScheduledTrip(trip)
	}

	switch primary.Type {
	case DisruptionTypeCancellation:
		return projectCancelledTrip(trip, *primary)
	case DisruptionTypeDiversion:
		return projectDivertedTrip(trip, *primary)
	case DisruptionTypeDelay:
		return projectDelayedTrip(trip, *primary)
	default:
		return projectScheduledTrip(trip)
	}
}

// projectScheduledTrip uses the estimates already saved by FR6.
func projectScheduledTrip(trip TripInstance) ProjectedTrip {
	stops := make([]ProjectedStop, 0, len(trip.Stops))
	for _, stop := range trip.Stops {
		sched := stop.ScheduledArrivalUTC.UTC()
		if stop.NotServed || stop.ServiceEffect != "" {
			status := stop.ServiceEffect
			if status == "" {
				status = StopStatusNotServed
			}
			stops = append(stops, ProjectedStop{
				StopID:              stop.StopID,
				Name:                stop.Name,
				ScheduledArrivalUTC: sched,
				EstimatedArrivalUTC: nil,
				StopStatus:          status,
			})
			continue
		}
		est := sched
		if stop.EstimatedArrivalUTC != nil {
			est = stop.EstimatedArrivalUTC.UTC()
		}
		status := StopStatusOnTime
		if est.After(sched) {
			status = StopStatusDelayed
		}
		stops = append(stops, ProjectedStop{
			StopID:              stop.StopID,
			Name:                stop.Name,
			ScheduledArrivalUTC: sched,
			EstimatedArrivalUTC: &est,
			StopStatus:          status,
		})
	}

	projected := ProjectedTrip{
		MaxCapacity:    trip.MaxCapacity,
		TripInstanceID: trip.TripInstanceID,
		LineID:         trip.LineID,
		Status:         TripStatusOnTime,
		Stops:          stops,
	}
	if trip.OperationalDisruption != nil {
		projected.Disruption = trip.OperationalDisruption
		switch projected.Disruption.Type {
		case DisruptionTypeCancellation:
			projected.Status = TripStatusCancelled
		case DisruptionTypeDiversion:
			projected.Status = TripStatusDiverted
		}
		return projected
	}
	if trip.DelayMinutes > 0 {
		projected.Status = TripStatusDelayed
		projected.Disruption = &ProjectedDisruption{
			Type:         DisruptionTypeDelay,
			DelayMinutes: &trip.DelayMinutes,
		}
	}
	return projected
}

func projectDelayedTrip(trip TripInstance, d Disruption) ProjectedTrip {
	delay := max(0, d.DelayMinutes)
	stops := make([]ProjectedStop, 0, len(trip.Stops))

	for _, stop := range trip.Stops {
		sched := stop.ScheduledArrivalUTC.UTC()
		if stop.NotServed {
			stops = append(stops, ProjectedStop{
				StopID:              stop.StopID,
				Name:                stop.Name,
				ScheduledArrivalUTC: sched,
				EstimatedArrivalUTC: nil,
				StopStatus:          StopStatusNotServed,
			})
			continue
		}

		if !isStopAffectedForSequencedChange(stop, trip.Stops, d) {
			est := sched
			stops = append(stops, ProjectedStop{
				StopID:              stop.StopID,
				Name:                stop.Name,
				ScheduledArrivalUTC: sched,
				EstimatedArrivalUTC: &est,
				StopStatus:          StopStatusOnTime,
			})
			continue
		}

		// AM-10: apply constant delay offset to remaining stops unless a per-stop estimate is set.
		var est time.Time
		if stop.EstimatedArrivalUTC != nil {
			est = stop.EstimatedArrivalUTC.UTC()
		} else {
			est = sched.Add(time.Duration(delay) * time.Minute)
		}

		stops = append(stops, ProjectedStop{
			StopID:              stop.StopID,
			Name:                stop.Name,
			ScheduledArrivalUTC: sched,
			EstimatedArrivalUTC: &est,
			StopStatus:          StopStatusDelayed,
		})
	}

	return ProjectedTrip{
		MaxCapacity:    trip.MaxCapacity,
		TripInstanceID: trip.TripInstanceID,
		LineID:         trip.LineID,
		Status:         TripStatusDelayed,
		Disruption: &ProjectedDisruption{
			Type:           DisruptionTypeDelay,
			DelayMinutes:   &delay,
			DivertedToLine: nil,
			Message:        d.Message,
		},
		Stops: stops,
	}
}

func projectCancelledTrip(trip TripInstance, d Disruption) ProjectedTrip {
	stops := make([]ProjectedStop, 0, len(trip.Stops))

	for _, stop := range trip.Stops {
		sched := stop.ScheduledArrivalUTC.UTC()
		if !isStopAffectedForSequencedChange(stop, trip.Stops, d) {
			est := sched
			stops = append(stops, ProjectedStop{
				StopID:              stop.StopID,
				Name:                stop.Name,
				ScheduledArrivalUTC: sched,
				EstimatedArrivalUTC: &est,
				StopStatus:          StopStatusOnTime,
			})
			continue
		}

		// FR7: subsequent affected stops are marked CANCELLED with no estimated arrival.
		stops = append(stops, ProjectedStop{
			StopID:              stop.StopID,
			Name:                stop.Name,
			ScheduledArrivalUTC: sched,
			EstimatedArrivalUTC: nil,
			StopStatus:          StopStatusCancelled,
		})
	}

	return ProjectedTrip{
		MaxCapacity:    trip.MaxCapacity,
		TripInstanceID: trip.TripInstanceID,
		LineID:         trip.LineID,
		Status:         TripStatusCancelled,
		Disruption: &ProjectedDisruption{
			Type:           DisruptionTypeCancellation,
			DelayMinutes:   nil,
			DivertedToLine: nil,
			Message:        d.Message,
		},
		Stops: stops,
	}
}

func projectDivertedTrip(trip TripInstance, d Disruption) ProjectedTrip {
	skippedSet := make(map[string]struct{}, len(d.SkippedStopIDs))
	for _, id := range d.SkippedStopIDs {
		if trimmed := strings.TrimSpace(id); trimmed != "" {
			skippedSet[trimmed] = struct{}{}
		}
	}

	stops := make([]ProjectedStop, 0, len(trip.Stops)+len(d.ReplacementStops))
	insertedReplacements := false

	appendReplacements := func() {
		if insertedReplacements || len(d.ReplacementStops) == 0 {
			return
		}
		insertedReplacements = true
		fromLine := trip.LineID
		for _, rep := range d.ReplacementStops {
			sched := rep.ScheduledArrivalUTC.UTC()
			est := sched
			if rep.EstimatedArrivalUTC != nil {
				est = rep.EstimatedArrivalUTC.UTC()
			}
			// AM-11: replacement stops show that they are diverted from the original line.
			stops = append(stops, ProjectedStop{
				StopID:              rep.StopID,
				Name:                rep.Name,
				ScheduledArrivalUTC: sched,
				EstimatedArrivalUTC: &est,
				StopStatus:          StopStatusDivertedFromLine,
				DivertedFromLine:    &fromLine,
			})
		}
	}

	lastSkippedIndex := -1
	for i, stop := range trip.Stops {
		if isStopSkippedByDiversion(stop, trip.Stops, d, skippedSet) {
			lastSkippedIndex = i
		}
	}

	for i, stop := range trip.Stops {
		sched := stop.ScheduledArrivalUTC.UTC()
		if isStopSkippedByDiversion(stop, trip.Stops, d, skippedSet) {
			stops = append(stops, ProjectedStop{
				StopID:              stop.StopID,
				Name:                stop.Name,
				ScheduledArrivalUTC: sched,
				EstimatedArrivalUTC: nil,
				StopStatus:          StopStatusNotServed,
			})
			if i == lastSkippedIndex {
				appendReplacements()
			}
			continue
		}

		est := sched
		stops = append(stops, ProjectedStop{
			StopID:              stop.StopID,
			Name:                stop.Name,
			ScheduledArrivalUTC: sched,
			EstimatedArrivalUTC: &est,
			StopStatus:          StopStatusOnTime,
		})
	}

	appendReplacements()

	var divertedTo *string
	if trimmed := strings.TrimSpace(d.DivertedToLine); trimmed != "" {
		divertedTo = &trimmed
	}

	return ProjectedTrip{
		MaxCapacity:    trip.MaxCapacity,
		TripInstanceID: trip.TripInstanceID,
		LineID:         trip.LineID,
		Status:         TripStatusDiverted,
		Disruption: &ProjectedDisruption{
			Type:           DisruptionTypeDiversion,
			DelayMinutes:   nil,
			DivertedToLine: divertedTo,
			Message:        d.Message,
		},
		Stops: stops,
	}
}

func matchingActiveDisruptions(trip TripInstance, disruptions []Disruption) []Disruption {
	var matching []Disruption
	for _, d := range disruptions {
		// MI-04: resolved disruptions do not affect live trip projections.
		if d.Status != DisruptionStateActive {
			continue
		}
		if disruptionAppliesToTrip(trip, d) {
			matching = append(matching, d)
		}
	}
	return matching
}

func disruptionAppliesToTrip(trip TripInstance, d Disruption) bool {
	switch d.Scope {
	case DisruptionScopeTrip:
		return d.TripInstanceID == trip.TripInstanceID
	case DisruptionScopeLine:
		return d.LineID == trip.LineID && tripOverlapsWindow(trip.Stops, d.StartTime, d.EndTime)
	case DisruptionScopeStop:
		return tripHasStopInWindow(trip.Stops, d.StopID, d.StartTime, d.EndTime)
	case DisruptionScopePeriod:
		if d.LineID != "" && d.LineID != trip.LineID {
			return false
		}
		if d.StopID != "" {
			return tripHasStopInWindow(trip.Stops, d.StopID, d.StartTime, d.EndTime)
		}
		return tripOverlapsWindow(trip.Stops, d.StartTime, d.EndTime)
	default:
		return false
	}
}

func tripOverlapsWindow(stops []ScheduledStop, start, end time.Time) bool {
	if start.IsZero() && end.IsZero() {
		return true
	}
	for _, stop := range stops {
		if timeInWindow(stop.ScheduledArrivalUTC.UTC(), start, end) {
			return true
		}
	}
	return false
}

func tripHasStopInWindow(stops []ScheduledStop, stopID string, start, end time.Time) bool {
	if stopID == "" {
		return false
	}
	for _, stop := range stops {
		if stop.StopID == stopID && timeInWindow(stop.ScheduledArrivalUTC.UTC(), start, end) {
			return true
		}
	}
	return false
}

func timeInWindow(t, start, end time.Time) bool {
	if !start.IsZero() && t.Before(start.UTC()) {
		return false
	}
	if !end.IsZero() && t.After(end.UTC()) {
		return false
	}
	return true
}

// selectPrimaryDisruption resolves precedence when multiple active disruptions match:
// CANCELLATION > DIVERSION > DELAY (or highest delay if multiple delays apply).
func selectPrimaryDisruption(active []Disruption) *Disruption {
	if len(active) == 0 {
		return nil
	}

	best := active[0]
	for _, candidate := range active[1:] {
		if disruptionPriority(candidate.Type) > disruptionPriority(best.Type) {
			best = candidate
			continue
		}
		if candidate.Type == best.Type && candidate.Type == DisruptionTypeDelay && candidate.DelayMinutes > best.DelayMinutes {
			best = candidate
		}
	}
	return &best
}

func disruptionPriority(t DisruptionType) int {
	switch t {
	case DisruptionTypeCancellation:
		return 3
	case DisruptionTypeDiversion:
		return 2
	case DisruptionTypeDelay:
		return 1
	default:
		return 0
	}
}

func isStopAffectedForSequencedChange(stop ScheduledStop, allStops []ScheduledStop, d Disruption) bool {
	if stop.Completed {
		return false
	}
	if d.Scope == DisruptionScopeStop && d.StopID != "" {
		stopIdx := slices.IndexFunc(allStops, func(s ScheduledStop) bool {
			return s.StopID == stop.StopID
		})
		targetIdx := slices.IndexFunc(allStops, func(s ScheduledStop) bool {
			return s.StopID == d.StopID
		})
		if targetIdx >= 0 && stopIdx < targetIdx {
			return false
		}
	}
	return timeInWindow(stop.ScheduledArrivalUTC.UTC(), d.StartTime, d.EndTime)
}

func isStopSkippedByDiversion(stop ScheduledStop, allStops []ScheduledStop, d Disruption, skippedSet map[string]struct{}) bool {
	if stop.NotServed {
		return true
	}
	if stop.Completed {
		return false
	}
	if len(skippedSet) > 0 {
		_, skipped := skippedSet[stop.StopID]
		return skipped
	}
	if d.Scope == DisruptionScopeStop && d.StopID != "" {
		return stop.StopID == d.StopID && timeInWindow(stop.ScheduledArrivalUTC.UTC(), d.StartTime, d.EndTime)
	}
	return isStopAffectedForSequencedChange(stop, allStops, d)
}
