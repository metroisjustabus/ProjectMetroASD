package api

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

func (h *Auth) registerDisruptionWrites(router *gin.RouterGroup) {
	router.POST("/trips/:trip_instance_id/disruptions", noStore, h.authAvailable, h.staffMutation, h.createDisruption)
	router.POST("/disruptions/:disruption_id/resolve", noStore, h.authAvailable, h.staffMutation, h.resolveDisruption)
	router.POST("/disruptions/:disruption_id/resume", noStore, h.authAvailable, h.staffMutation, h.resumeDisruption)
	router.POST("/trips/:trip_instance_id/delays", noStore, h.authAvailable, h.staffMutation, h.recordDelay)
}

func (h *Auth) staffMutation(c *gin.Context) {
	session, ok := h.requireSession(c)
	if !ok {
		c.Abort()
		return
	}
	if session.Role != store.RoleStaff {
		c.Abort()
		writeError(c, http.StatusForbidden, "forbidden", "This operation requires a staff account")
		return
	}
	if !h.checkCSRF(c, session) || !h.touch(c, &session) {
		c.Abort()
		return
	}
	c.Next()
}

func (h *Auth) createDisruption(c *gin.Context) {
	var input store.DisruptionInput
	if !decodeAuthRequest(c, &input) {
		return
	}
	change, err := h.store.CreateDisruption(c.Request.Context(), c.Param("trip_instance_id"), input, h.now())
	respondDisruption(c, change, http.StatusCreated, err)
	if err == nil {
		h.publishAfterCommit(c.Request.Context(), disruptionEvent(change.Disruption))
	}
}

func (h *Auth) resolveDisruption(c *gin.Context) {
	var input struct {
		Outcome string `json:"outcome"`
	}
	if !decodeAuthRequest(c, &input) {
		return
	}
	change, err := h.store.ResolveDisruption(c.Request.Context(), c.Param("disruption_id"), input.Outcome, h.now())
	respondDisruption(c, change, http.StatusOK, err)
	if err == nil {
		h.publishAfterCommit(c.Request.Context(), resolvedEvent(change.Disruption))
	}
}

// recordDelay registers the total delay of a trip (spec 027, FR6). 201 for a new state, 200 when
// the same update is repeated (DE-04).
func (h *Auth) recordDelay(c *gin.Context) {
	var input store.DelayInput
	if !decodeAuthRequest(c, &input) {
		return
	}
	change, err := h.store.RecordTripDelay(c.Request.Context(), c.Param("trip_instance_id"), input, h.now())
	if err != nil {
		respondDisruption(c, store.DisruptionChange{}, http.StatusOK, err)
		return
	}
	status := http.StatusCreated
	if change.Replayed {
		status = http.StatusOK
	}
	c.JSON(status, change)
	h.publishAfterCommit(c.Request.Context(), delayEvents(change)...)
}

func (h *Auth) resumeDisruption(c *gin.Context) {
	var input struct {
		FirstStopScheduleID string `json:"first_stop_schedule_id"`
		DelayMinutes        *int   `json:"delay_minutes"`
	}
	if !decodeAuthRequest(c, &input) {
		return
	}
	if input.DelayMinutes == nil {
		writeError(c, http.StatusBadRequest, "invalid_disruption", "Confirm the total delay in minutes")
		return
	}
	change, err := h.store.ResumeDisruption(c.Request.Context(), c.Param("disruption_id"),
		input.FirstStopScheduleID, *input.DelayMinutes, h.now())
	respondDisruption(c, change, http.StatusOK, err)
	if err == nil && change.ClosedDelay != nil {
		h.publishAfterCommit(c.Request.Context(), resolvedEvent(*change.ClosedDelay))
	}
}

func respondDisruption(c *gin.Context, change store.DisruptionChange, status int, err error) {
	switch {
	case err == nil:
		c.JSON(status, change)
	case errors.Is(err, store.ErrNotFound):
		NotFound(c)
	case errors.Is(err, store.ErrDisruptionInput), errors.Is(err, store.ErrInvalidDelay), errors.Is(err, store.ErrInvalidDelayStop):
		writeError(c, http.StatusBadRequest, "invalid_disruption", err.Error())
	case errors.Is(err, store.ErrDisruptionConflict), errors.Is(err, store.ErrDelayOrder):
		writeError(c, http.StatusConflict, "disruption_conflict", err.Error())
	default:
		requestLogger(c, slog.Default()).ErrorContext(c.Request.Context(), "Core disruption operation failed", "route", c.FullPath(), "error", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "Could not complete the request")
	}
}
