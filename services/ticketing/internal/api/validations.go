package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/coreclient"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/store"
)

type validationJSON struct {
	ID                  string  `json:"id"`
	TicketID            string  `json:"ticket_id"`
	TripInstanceID      string  `json:"trip_instance_id"`
	StopID              *string `json:"stop_id"`
	ValidationTimestamp string  `json:"validation_timestamp"`
	Status              string  `json:"status"`
	RemainingJourneys   *int    `json:"remaining_journeys"`
	Reason              *string `json:"reason"`
	TripFull            bool    `json:"trip_full"`
}

func toValidationJSON(v store.Validation) validationJSON {
	out := validationJSON{
		ID:                  v.ID,
		TicketID:            v.TicketID,
		TripInstanceID:      v.TripInstanceID,
		StopID:              v.StopID,
		ValidationTimestamp: v.ValidationTimestamp.UTC().Format(time.RFC3339),
		Status:              v.Status,
		RemainingJourneys:   v.RemainingJourneys,
		TripFull:            v.TripFull,
	}
	if v.Reason != "" {
		r := v.Reason
		out.Reason = &r
	}
	return out
}

type validationRequest struct {
	TicketID       string  `json:"ticket_id"`
	TripInstanceID string  `json:"trip_instance_id"`
	StopID         *string `json:"stop_id"`
}

// validateTicket implements POST /api/validations (STAFF, FR13) with a mandatory
// Idempotency-Key (NFR3). A known key is answered first, before Core is asked: same payload ->
// the original response (200), different payload -> 409 (TV-03). For a new key the trip is
// confirmed with Core (TV-07, NFR2): Core 404 -> 422; Core unreachable -> accepted only for
// trips confirmed before, else 503. Nothing is stored in either error case.
// The ticket's validity is checked at decision time, after Core answers (D25): a ticket that
// expires while Core is being asked is rejected, and validation_timestamp is that same instant.
func (s *Server) validateTicket(c *gin.Context) {
	key := strings.TrimSpace(c.GetHeader("Idempotency-Key"))
	if key == "" || len(key) > maxIdempotencyKeyLen {
		writeError(c, http.StatusBadRequest, "idempotency_key_required", "Idempotency-Key header is required (max 128 characters)")
		return
	}
	var req validationRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.TicketID) == "" || strings.TrimSpace(req.TripInstanceID) == "" {
		writeError(c, http.StatusBadRequest, "invalid_body", `body must be {"ticket_id", "trip_instance_id", "stop_id"?}`)
		return
	}
	ctx := c.Request.Context()
	vr := store.ValidationRequest{
		TicketID:       req.TicketID,
		TripInstanceID: req.TripInstanceID,
		StopID:         req.StopID,
		IdempotencyKey: key,
	}

	v, replayed, err := s.store.FindValidation(ctx, vr)
	if err == nil && !replayed {
		if !s.confirmTrip(c, req.TripInstanceID, s.cfg.Now()) {
			return
		}
		v, replayed, err = s.store.ValidateTicket(ctx, vr, s.cfg.Now())
	}
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(c, http.StatusNotFound, "ticket_not_found", "unknown ticket")
		return
	case errors.Is(err, store.ErrConflict):
		writeError(c, http.StatusConflict, "idempotency_conflict", "Idempotency-Key already used with a different request")
		return
	case err != nil:
		_ = c.Error(err)
		writeError(c, http.StatusInternalServerError, "internal_error", "could not validate the ticket")
		return
	}
	status := http.StatusCreated
	if replayed {
		status = http.StatusOK
	}
	c.JSON(status, toValidationJSON(v))
}

// confirmTrip writes the error response and returns false when the trip cannot be confirmed.
func (s *Server) confirmTrip(c *gin.Context, tripID string, now time.Time) bool {
	ctx := c.Request.Context()
	var err error
	var capacity int
	if s.cfg.Trips == nil {
		err = coreclient.ErrUnavailable
	} else if checker, ok := s.cfg.Trips.(tripCapacityChecker); ok {
		capacity, err = checker.TripCapacity(ctx, tripID)
	} else {
		err = s.cfg.Trips.TripExists(ctx, tripID)
	}
	switch {
	case err == nil:
		if err := s.store.MarkTripKnownCapacity(ctx, tripID, capacity, now); err != nil {
			_ = c.Error(err)
			if capacity > 0 {
				writeError(c, http.StatusInternalServerError, "internal_error", "could not cache trip capacity")
				return false
			} // legacy existence cache remains best effort
		}
		return true
	case errors.Is(err, coreclient.ErrTripNotFound):
		writeError(c, http.StatusUnprocessableEntity, "trip_not_found", "unknown trip instance")
		return false
	}
	_ = c.Error(err)
	known, kerr := s.store.IsTripKnown(ctx, tripID)
	if kerr == nil && known {
		s.cfg.Logger.Warn("core unavailable, using cached trip", "trip_instance_id", tripID, "error", err)
		return true
	}
	writeError(c, http.StatusServiceUnavailable, "core_unavailable", "could not confirm the trip with Core, try again")
	return false
}

// listValidations implements GET /api/validations?ticket_id= | ?trip_instance_id= (STAFF, FR14).
func (s *Server) listValidations(c *gin.Context) {
	ticketID, tripID := c.Query("ticket_id"), c.Query("trip_instance_id")
	if (ticketID == "") == (tripID == "") {
		writeError(c, http.StatusBadRequest, "invalid_query", "give exactly one of ticket_id or trip_instance_id")
		return
	}
	list, err := s.store.ListValidations(c.Request.Context(), ticketID, tripID)
	if err != nil {
		_ = c.Error(err)
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read validations")
		return
	}
	out := make([]validationJSON, 0, len(list))
	for _, v := range list {
		out = append(out, toValidationJSON(v))
	}
	c.JSON(http.StatusOK, out)
}
