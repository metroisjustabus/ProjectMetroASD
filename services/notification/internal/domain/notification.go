package domain

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Notification types (spec 013, decision 4). RESOLVED is the informational notification of MI-04.
const (
	NotificationDelay        = "DELAY"
	NotificationCancellation = "CANCELLATION"
	NotificationDiversion    = "DIVERSION"
	NotificationResolved     = "RESOLVED"
)

// Notification statuses (Dados_Seed table 17).
const (
	StatusPending = "PENDING"
	StatusSent    = "SENT"
	StatusRead    = "READ"
)

// Notification is one message for one passenger about one disruption.
type Notification struct {
	ID               string
	UserID           string
	DisruptionID     string
	Title            string
	Message          string
	DeduplicationKey string
	Channel          string
	Status           string
	CreatedAt        string // UTC ISO-8601
	DeliveryAttempts int    // failed deliveries so far (spec 014)
}

// Type is the notification type (DELAY, CANCELLATION, DIVERSION or RESOLVED): the last part of
// DeduplicationKey, so it needs no column of its own (spec 015, WN-01).
func (n Notification) Type() string {
	if i := strings.LastIndexByte(n.DeduplicationKey, ':'); i >= 0 {
		return n.DeduplicationKey[i+1:]
	}
	return ""
}

// DeduplicationKey is <user_id>:<disruption_id>:<type> (AM-12, AGENTS.md section 4.5).
func DeduplicationKey(userID, disruptionID, notificationType string) string {
	return userID + ":" + disruptionID + ":" + notificationType
}

// DisruptionPayload is the payload of the four Core disruption events
// (contracts/events/trip-disruption-base.json and the per-event extensions).
type DisruptionPayload struct {
	DisruptionID     string     `json:"disruption_id"`
	DisruptionType   string     `json:"disruption_type"`
	TripInstanceID   string     `json:"trip_instance_id"`
	TripTemplateID   string     `json:"trip_template_id"`
	LineID           string     `json:"line_id"`
	LineCode         *string    `json:"line_code"`
	ServiceDate      string     `json:"service_date"`
	DepartureTime    string     `json:"departure_time"`
	StopIDs          []string   `json:"stop_ids"`
	Description      string     `json:"description"`
	DelayMinutes     *int       `json:"delay_minutes"`
	DivertedToLineID *string    `json:"diverted_to_line_id"`
	SkippedStopIDs   []string   `json:"skipped_stop_ids"`
	ResolvedAt       *time.Time `json:"resolved_at"`
}

// DisruptionEvent is a validated disruption event ready for matching.
type DisruptionEvent struct {
	EventType string
	Payload   DisruptionPayload
	// NotificationType is DELAY, CANCELLATION, DIVERSION or RESOLVED.
	NotificationType string
	// PreferenceType is the disruption type whose preference decides (spec 013, decision 2): for
	// DisruptionResolved it is the type of the original disruption.
	PreferenceType string
}

// expectedDisruptionType maps each event to the disruption_type its payload must carry
// ("" = any, for DisruptionResolved).
var expectedDisruptionType = map[string]string{
	"TripDelayed":        DisruptionDelay,
	"TripCancelled":      DisruptionCancellation,
	"TripDiverted":       DisruptionDiversion,
	"DisruptionResolved": "",
}

// IsDisruptionEvent reports whether eventType is one of the four Core disruption events.
func IsDisruptionEvent(eventType string) bool {
	_, ok := expectedDisruptionType[eventType]
	return ok
}

// ParseDisruptionEvent decodes and checks a disruption payload against the contract. Ids are
// normalised to lower case so they compare equal to stored subscription targets.
func ParseDisruptionEvent(eventType string, payload []byte) (DisruptionEvent, error) {
	want, ok := expectedDisruptionType[eventType]
	if !ok {
		return DisruptionEvent{}, fmt.Errorf("%w: %q is not a disruption event", ErrInvalid, eventType)
	}
	var p DisruptionPayload
	dec := json.NewDecoder(bytes.NewReader(payload))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return DisruptionEvent{}, fmt.Errorf("%w: payload: %v", ErrInvalid, err)
	}
	if err := p.checkOptionalFields(eventType, payload); err != nil {
		return DisruptionEvent{}, err
	}
	if err := p.normalise(); err != nil {
		return DisruptionEvent{}, err
	}
	switch p.DisruptionType {
	case DisruptionDelay, DisruptionCancellation, DisruptionDiversion:
	default:
		return DisruptionEvent{}, fmt.Errorf("%w: unknown disruption_type %q", ErrInvalid, p.DisruptionType)
	}
	if want != "" && p.DisruptionType != want {
		return DisruptionEvent{}, fmt.Errorf("%w: %s must have disruption_type %s", ErrInvalid, eventType, want)
	}
	if err := p.checkExtras(eventType); err != nil {
		return DisruptionEvent{}, err
	}

	ev := DisruptionEvent{EventType: eventType, Payload: p, PreferenceType: p.DisruptionType}
	switch eventType {
	case "TripDelayed":
		ev.NotificationType = NotificationDelay
	case "TripCancelled":
		ev.NotificationType = NotificationCancellation
	case "TripDiverted":
		ev.NotificationType = NotificationDiversion
	default:
		ev.NotificationType = NotificationResolved
	}
	return ev, nil
}

// checkOptionalFields validates field presence and reads a null stop list as an empty list. A producer that encodes an
// empty Go slice sends null instead of [], and rejecting it would send the event to the DLQ and
// notify nobody (PR #58/#60 review). Only a field that is present is changed: a missing stop_ids,
// or a missing skipped_stop_ids on TripDiverted, is still rejected as the contract requires.
func (p *DisruptionPayload) checkOptionalFields(eventType string, payload []byte) error {
	var keys map[string]json.RawMessage
	if json.Unmarshal(payload, &keys) != nil {
		return nil // not a single JSON object: leave the payload as decoded, normalise rejects it
	}
	if _, ok := keys["line_code"]; ok && p.LineCode == nil {
		return fmt.Errorf("%w: line_code must be a string when present", ErrInvalid)
	}
	if _, ok := keys["stop_ids"]; ok && p.StopIDs == nil {
		p.StopIDs = []string{}
	}
	if _, ok := keys["skipped_stop_ids"]; ok && p.SkippedStopIDs == nil && eventType == "TripDiverted" {
		p.SkippedStopIDs = []string{}
	}
	return nil
}

// normalise checks the required base fields and lower-cases every id.
func (p *DisruptionPayload) normalise() error {
	ids := map[string]*string{
		"disruption_id": &p.DisruptionID, "trip_instance_id": &p.TripInstanceID,
		"trip_template_id": &p.TripTemplateID, "line_id": &p.LineID,
	}
	for name, v := range ids {
		id, err := NormalizeUUID(*v)
		if err != nil {
			return fmt.Errorf("%w: %s must be a UUID", ErrInvalid, name)
		}
		*v = id
	}
	if _, err := time.Parse("2006-01-02", p.ServiceDate); err != nil {
		return fmt.Errorf("%w: service_date must be YYYY-MM-DD", ErrInvalid)
	}
	if !validClock(p.DepartureTime) {
		return fmt.Errorf("%w: departure_time must be HH:MM or HH:MM:SS", ErrInvalid)
	}
	if p.StopIDs == nil {
		return fmt.Errorf("%w: stop_ids is required", ErrInvalid)
	}
	if err := normaliseIDs(p.StopIDs, "stop_ids"); err != nil {
		return err
	}
	if err := normaliseIDs(p.SkippedStopIDs, "skipped_stop_ids"); err != nil {
		return err
	}
	if p.DivertedToLineID != nil {
		id, err := NormalizeUUID(*p.DivertedToLineID)
		if err != nil {
			return fmt.Errorf("%w: diverted_to_line_id must be a UUID or null", ErrInvalid)
		}
		p.DivertedToLineID = &id
	}
	return nil
}

var lineCodePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

// checkExtras enforces the per-event fields of the contract: required where the event defines
// them, absent otherwise (each event schema has unevaluatedProperties: false).
func (p *DisruptionPayload) checkExtras(eventType string) error {
	has := map[string]bool{
		"line_code":           p.LineCode != nil,
		"delay_minutes":       p.DelayMinutes != nil,
		"diverted_to_line_id": p.DivertedToLineID != nil,
		"skipped_stop_ids":    p.SkippedStopIDs != nil,
		"resolved_at":         p.ResolvedAt != nil,
	}
	allowed := map[string][]string{
		"TripDelayed":        {"delay_minutes"},
		"TripCancelled":      {"line_code"},
		"TripDiverted":       {"diverted_to_line_id", "skipped_stop_ids"},
		"DisruptionResolved": {"resolved_at"},
	}[eventType]
	required := map[string]string{"TripDelayed": "delay_minutes", "TripDiverted": "skipped_stop_ids", "DisruptionResolved": "resolved_at"}[eventType]
	if required != "" && !has[required] {
		return fmt.Errorf("%w: %s requires %s", ErrInvalid, eventType, required)
	}
	for field, present := range has {
		if present && !contains(allowed, field) {
			return fmt.Errorf("%w: %s does not allow %s", ErrInvalid, eventType, field)
		}
	}
	if p.LineCode != nil && !lineCodePattern.MatchString(*p.LineCode) {
		return fmt.Errorf("%w: invalid line_code", ErrInvalid)
	}
	if p.DelayMinutes != nil && *p.DelayMinutes < 0 {
		return fmt.Errorf("%w: delay_minutes must be >= 0", ErrInvalid)
	}
	return nil
}

// Text builds the English title and message (spec 013, decision 4; MI-09).
func (ev DisruptionEvent) Text() (title, message string) {
	p := ev.Payload
	trip := fmt.Sprintf("The %s trip on %s", shortClock(p.DepartureTime), p.ServiceDate)
	switch ev.NotificationType {
	case NotificationDelay:
		title = "Trip delayed"
		message = fmt.Sprintf("%s is running %d minutes late.", trip, *p.DelayMinutes)
	case NotificationCancellation:
		title = "Trip cancelled"
		// R5 / FR20: older v1 events have no line code and keep the original text.
		if p.LineCode != nil {
			trip = fmt.Sprintf("The %s trip on line %s on %s", shortClock(p.DepartureTime), *p.LineCode, p.ServiceDate)
		}
		message = trip + " has been cancelled."
	case NotificationDiversion:
		title = "Trip diverted"
		message = trip + " is diverted"
		if n := len(p.SkippedStopIDs); n > 0 {
			message += fmt.Sprintf("; %d stop(s) will not be served", n)
		}
		message += "."
	default:
		title = "Disruption resolved"
		message = fmt.Sprintf("The %s affecting %s is over.", strings.ToLower(p.DisruptionType), strings.ToLower(trip[:1])+trip[1:])
	}
	if d := strings.TrimSpace(p.Description); d != "" {
		message += " " + d
	}
	return title, message
}

func normaliseIDs(ids []string, field string) error {
	for i, raw := range ids {
		id, err := NormalizeUUID(raw)
		if err != nil {
			return fmt.Errorf("%w: %s must contain UUIDs", ErrInvalid, field)
		}
		ids[i] = id
	}
	return nil
}

func validClock(s string) bool {
	for _, layout := range []string{"15:04", "15:04:05"} {
		if _, err := time.Parse(layout, s); err == nil {
			return true
		}
	}
	return false
}

// shortClock turns "08:30:00" into "08:30".
func shortClock(s string) string {
	if len(s) >= 5 {
		return s[:5]
	}
	return s
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
