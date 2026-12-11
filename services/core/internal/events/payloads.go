package events

import "time"

// Payload types matching contracts/events (column names from Dados_Seed). Times must be UTC.

// TripDisruption holds the fields shared by the four disruption events
// (contracts/events/trip-disruption-base.json). Publish one event per affected trip instance
// (AM-09).
type TripDisruption struct {
	DisruptionID   string   `json:"disruption_id"`
	DisruptionType string   `json:"disruption_type"` // DELAY, CANCELLATION or DIVERSION
	TripInstanceID string   `json:"trip_instance_id"`
	TripTemplateID string   `json:"trip_template_id"`
	LineID         string   `json:"line_id"`
	ServiceDate    string   `json:"service_date"`   // YYYY-MM-DD
	DepartureTime  string   `json:"departure_time"` // HH:MM or HH:MM:SS
	StopIDs        []string `json:"stop_ids"`
	Description    string   `json:"description,omitempty"`
}

// TripDelayedPayload is the payload of TripDelayed (DisruptionType DELAY).
type TripDelayedPayload struct {
	TripDisruption
	DelayMinutes int `json:"delay_minutes"`
}

// TripCancelledPayload is the payload of TripCancelled (DisruptionType CANCELLATION).
type TripCancelledPayload struct {
	TripDisruption
	LineCode string `json:"line_code,omitempty"`
}

// TripDivertedPayload is the payload of TripDiverted (DisruptionType DIVERSION).
type TripDivertedPayload struct {
	TripDisruption
	DivertedToLineID *string  `json:"diverted_to_line_id"` // nil = no target line
	SkippedStopIDs   []string `json:"skipped_stop_ids"`
}

// DisruptionResolvedPayload is the payload of DisruptionResolved (MI-04).
type DisruptionResolvedPayload struct {
	TripDisruption
	ResolvedAt time.Time `json:"resolved_at"`
}

// withEmptyLists returns payload with nil stop lists replaced by empty ones. A nil Go slice is
// encoded as null, but the contracts require arrays and Notification rejects null, which would
// send the event to the DLQ and notify nobody (PR #58 review). Pointers are copied, so the
// caller's value is never changed; other types are returned as they are.
func withEmptyLists(payload any) any {
	switch p := payload.(type) {
	case *TripDelayedPayload:
		if p != nil {
			return withEmptyLists(*p)
		}
	case *TripCancelledPayload:
		if p != nil {
			return withEmptyLists(*p)
		}
	case *TripDivertedPayload:
		if p != nil {
			return withEmptyLists(*p)
		}
	case *DisruptionResolvedPayload:
		if p != nil {
			return withEmptyLists(*p)
		}
	case TripDelayedPayload:
		p.StopIDs = emptyIfNil(p.StopIDs)
		return p
	case TripCancelledPayload:
		p.StopIDs = emptyIfNil(p.StopIDs)
		return p
	case TripDivertedPayload:
		p.StopIDs = emptyIfNil(p.StopIDs)
		p.SkippedStopIDs = emptyIfNil(p.SkippedStopIDs)
		return p
	case DisruptionResolvedPayload:
		p.StopIDs = emptyIfNil(p.StopIDs)
		return p
	}
	return payload
}

func emptyIfNil(ids []string) []string {
	if ids == nil {
		return []string{}
	}
	return ids
}
