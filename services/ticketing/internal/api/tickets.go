package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/domain"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/events"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/store"
)

const maxIdempotencyKeyLen = 128

type ticketTypeJSON struct {
	ID                string  `json:"id"`
	Code              string  `json:"code"`
	Name              string  `json:"name"`
	PriceCents        int64   `json:"price_cents"`
	ValidityHours     int     `json:"validity_hours"`
	MaxJourneys       *int    `json:"max_journeys"`
	LineRestrictionID *string `json:"line_restriction_id"`
	Conditions        *string `json:"conditions"`
}

type ticketJSON struct {
	ID                string `json:"id"`
	TicketTypeID      string `json:"ticket_type_id"`
	TicketTypeCode    string `json:"ticket_type_code"`
	TicketTypeName    string `json:"ticket_type_name"`
	PriceCents        int64  `json:"price_cents"`
	PurchaseTimestamp string `json:"purchase_timestamp"`
	ValidUntil        string `json:"valid_until"`
	RemainingJourneys *int   `json:"remaining_journeys"`
	Status            string `json:"status"`
	RemainingSeconds  int64  `json:"remaining_seconds"`
}

// toTicketJSON applies the status at "now" (FR12: correct even before the expiry job runs).
func toTicketJSON(t domain.Ticket, now time.Time) ticketJSON {
	return ticketJSON{
		ID:                t.ID,
		TicketTypeID:      t.TicketTypeID,
		TicketTypeCode:    t.TicketTypeCode,
		TicketTypeName:    t.TicketTypeName,
		PriceCents:        t.PriceCents,
		PurchaseTimestamp: t.PurchaseTimestamp.UTC().Format(time.RFC3339),
		ValidUntil:        t.ValidUntil.UTC().Format(time.RFC3339),
		RemainingJourneys: t.RemainingJourneys,
		Status:            domain.EffectiveStatus(t, now),
		RemainingSeconds:  domain.RemainingSeconds(t, now),
	}
}

func (s *Server) listTicketTypes(c *gin.Context) {
	types, err := s.store.ListTicketTypes(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read ticket types")
		return
	}
	out := make([]ticketTypeJSON, 0, len(types))
	for _, tt := range types {
		out = append(out, ticketTypeJSON(tt))
	}
	c.JSON(http.StatusOK, out)
}

type purchaseRequest struct {
	TicketTypeID string `json:"ticket_type_id"`
}

// purchaseTicket implements POST /api/tickets (FR10) with a mandatory Idempotency-Key (NFR3):
// 201 new ticket, 200 replay of the same request, 409 same key with a different request.
func (s *Server) purchaseTicket(c *gin.Context) {
	key := strings.TrimSpace(c.GetHeader("Idempotency-Key"))
	if key == "" || len(key) > maxIdempotencyKeyLen {
		writeError(c, http.StatusBadRequest, "idempotency_key_required", "Idempotency-Key header is required (max 128 characters)")
		return
	}
	var req purchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.TicketTypeID) == "" {
		writeError(c, http.StatusBadRequest, "invalid_body", `body must be {"ticket_type_id": "<id>"}`)
		return
	}
	now := s.cfg.Now()
	t, replayed, err := s.store.PurchaseTicket(c.Request.Context(), c.GetString(ctxUserID), req.TicketTypeID, key, now)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(c, http.StatusNotFound, "ticket_type_not_found", "unknown ticket type")
		return
	case errors.Is(err, store.ErrConflict):
		writeError(c, http.StatusConflict, "idempotency_conflict", "Idempotency-Key already used with a different request")
		return
	case err != nil:
		_ = c.Error(err)
		writeError(c, http.StatusInternalServerError, "internal_error", "could not buy the ticket")
		return
	}
	status := http.StatusCreated
	if replayed {
		status = http.StatusOK
	} else {
		s.publishPurchased(c.Request.Context(), t)
	}
	c.JSON(status, toTicketJSON(t, now))
}

// publishPurchased publishes TicketPurchased for a ticket that was just committed, in the
// background: the answer never waits for the broker nor fails because of it (spec 024 TE-01,
// TE-03, NFR1). A replay does not get here, so the same purchase is published once (NFR3).
func (s *Server) publishPurchased(ctx context.Context, t domain.Ticket) {
	if s.cfg.Events == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	go func() {
		if s.cfg.Published != nil {
			defer s.cfg.Published()
		}
		payload := events.TicketPurchasedPayload{
			TicketID:          t.ID,
			UserID:            t.UserID,
			TicketTypeID:      t.TicketTypeID,
			PurchaseTimestamp: t.PurchaseTimestamp.UTC(),
			ValidUntil:        t.ValidUntil.UTC(),
			RemainingJourneys: t.RemainingJourneys,
		}
		if tt, err := s.store.TicketType(ctx, t.TicketTypeID); err == nil {
			payload.LineRestrictionID = tt.LineRestrictionID
		}
		if _, err := s.cfg.Events.Publish(ctx, events.TicketPurchased, payload); err != nil {
			s.cfg.Logger.Warn("event not published", "event_type", events.TicketPurchased, "ticket_id", t.ID, "error", err)
		}
	}()
}

// listMyTickets implements GET /api/tickets/me (FR11): only the caller's tickets.
func (s *Server) listMyTickets(c *gin.Context) {
	tickets, err := s.store.ListUserTickets(c.Request.Context(), c.GetString(ctxUserID))
	if err != nil {
		_ = c.Error(err)
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read tickets")
		return
	}
	now := s.cfg.Now()
	out := make([]ticketJSON, 0, len(tickets))
	for _, t := range tickets {
		out = append(out, toTicketJSON(t, now))
	}
	c.JSON(http.StatusOK, out)
}
