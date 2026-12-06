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
