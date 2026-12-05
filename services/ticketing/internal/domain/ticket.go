package domain

import "time"

// Ticket statuses stored in passenger_tickets.status.
const (
	StatusActive  = "ACTIVE"
	StatusExpired = "EXPIRED"
)

// TicketType is a row of ticket_types. MaxJourneys nil means unlimited (AGENTS.md section 5.5).
type TicketType struct {
	ID                string
	Code              string
	Name              string
	PriceCents        int64
	ValidityHours     int
	MaxJourneys       *int
	LineRestrictionID *string
	Conditions        *string
}

// Ticket is a passenger ticket plus the type fields shown to the passenger.
type Ticket struct {
	ID                string
	UserID            string
	TicketTypeID      string
	TicketTypeCode    string
	TicketTypeName    string
	PriceCents        int64
	PurchaseTimestamp time.Time
	ValidUntil        time.Time
	RemainingJourneys *int
	Status            string
}

// NewTicket builds a new ACTIVE ticket bought at now (FR10): valid_until = purchase +
// validity_hours and remaining_journeys = max_journeys (nil when unlimited).
func NewTicket(id, userID string, tt TicketType, now time.Time) Ticket {
	now = now.UTC().Truncate(time.Second)
	var remaining *int
	if tt.MaxJourneys != nil {
		v := *tt.MaxJourneys
		remaining = &v
	}
	return Ticket{
		ID:                id,
		UserID:            userID,
		TicketTypeID:      tt.ID,
		TicketTypeCode:    tt.Code,
		TicketTypeName:    tt.Name,
		PriceCents:        tt.PriceCents,
		PurchaseTimestamp: now,
		ValidUntil:        now.Add(time.Duration(tt.ValidityHours) * time.Hour),
		RemainingJourneys: remaining,
		Status:            StatusActive,
	}
}

// EffectiveStatus is the status at instant now (FR12): EXPIRED when now >= valid_until or no
// journeys are left, whatever is stored, so reads are correct before the expiry job runs.
func EffectiveStatus(t Ticket, now time.Time) string {
	if t.Status == StatusExpired {
		return StatusExpired
	}
	if !now.Before(t.ValidUntil) {
		return StatusExpired
	}
	if t.RemainingJourneys != nil && *t.RemainingJourneys <= 0 {
		return StatusExpired
	}
	return StatusActive
}

// RemainingSeconds is the time left until valid_until, never negative; 0 for expired tickets.
func RemainingSeconds(t Ticket, now time.Time) int64 {
	if EffectiveStatus(t, now) == StatusExpired {
		return 0
	}
	return int64(t.ValidUntil.Sub(now) / time.Second)
}
