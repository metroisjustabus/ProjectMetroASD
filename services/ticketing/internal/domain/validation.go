package domain

import "time"

// Validation statuses stored in ticket_validations.status (FR13, AM-05).
const (
	ValidationAccepted  = "ACCEPTED"
	ValidationRejected  = "REJECTED"
	ValidationDuplicate = "DUPLICATE"
)

// Rejection reasons, returned in the response only (decision D9).
const (
	ReasonExpired        = "EXPIRED"
	ReasonNoJourneysLeft = "NO_JOURNEYS_LEFT"
)

// Decision is the outcome of validating a ticket on a trip.
type Decision struct {
	Status string
	Reason string // empty unless Status is REJECTED
}

// Validate decides the outcome of a new validation (FR13).
//   - A ticket already ACCEPTED on the same trip is a DUPLICATE (AM-05): no journey is consumed,
//     even if that acceptance used its last journey.
//   - No journeys left → REJECTED(NO_JOURNEYS_LEFT); expired by time or status → REJECTED(EXPIRED).
//   - Otherwise ACCEPTED; the caller consumes one journey for journey-count tickets.
func Validate(t Ticket, alreadyAcceptedOnTrip bool, now time.Time) Decision {
	if alreadyAcceptedOnTrip {
		return Decision{Status: ValidationDuplicate}
	}
	if t.RemainingJourneys != nil && *t.RemainingJourneys <= 0 {
		return Decision{Status: ValidationRejected, Reason: ReasonNoJourneysLeft}
	}
	if EffectiveStatus(t, now) == StatusExpired {
		return Decision{Status: ValidationRejected, Reason: ReasonExpired}
	}
	return Decision{Status: ValidationAccepted}
}
