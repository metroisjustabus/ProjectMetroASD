package events

import "time"

// Payload types matching contracts/events (column names from Dados_Seed). Times must be UTC.

// TicketPurchasedPayload is the payload of TicketPurchased (FR10).
type TicketPurchasedPayload struct {
	TicketID          string    `json:"ticket_id"`
	UserID            string    `json:"user_id"`
	TicketTypeID      string    `json:"ticket_type_id"`
	LineRestrictionID *string   `json:"line_restriction_id"` // nil = any line
	PurchaseTimestamp time.Time `json:"purchase_timestamp"`
	ValidUntil        time.Time `json:"valid_until"`
	RemainingJourneys *int      `json:"remaining_journeys"` // nil = unlimited (AGENTS.md 5.5)
}

// TicketExpiredPayload is the payload of TicketExpired (FR12).
type TicketExpiredPayload struct {
	TicketID  string    `json:"ticket_id"`
	UserID    string    `json:"user_id"`
	ExpiredAt time.Time `json:"expired_at"`
}
