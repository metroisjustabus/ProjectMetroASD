package api

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/jlduni/projectmetroasd/services/notification/internal/domain"
	"github.com/jlduni/projectmetroasd/services/notification/internal/store"
)

type subscriptionInput struct {
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
}

type subscriptionJSON struct {
	ID         string `json:"id"`
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
	CreatedAt  string `json:"created_at"`
}

// toJSON never includes user_id (spec 012 design).
func toJSON(s domain.Subscription) subscriptionJSON {
	return subscriptionJSON{ID: s.ID, TargetType: s.TargetType, TargetID: s.TargetID, CreatedAt: s.CreatedAt}
}

// bindTarget decodes and normalises a subscription body; on failure it has already answered 400.
func bindTarget(c *gin.Context) (string, string, bool) {
	var in subscriptionInput
	if !decodeStrict(c, &in) {
		return "", "", false
	}
	targetType, targetID, err := domain.NormalizeTarget(in.TargetType, in.TargetID)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return "", "", false
	}
	return targetType, targetID, true
}

// pathID reads and normalises the :id path parameter; on failure it has already answered 400.
func pathID(c *gin.Context) (string, bool) {
	id, err := domain.NormalizeUUID(c.Param("id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "id must be a UUID")
		return "", false
	}
	return id, true
}

func (s *Server) listSubscriptions(c *gin.Context) {
	subs, err := s.store.ListSubscriptions(c.Request.Context(), c.GetString(ctxUserID))
	if err != nil {
		s.internalError(c, err)
		return
	}
	out := make([]subscriptionJSON, 0, len(subs))
	for _, sub := range subs {
		out = append(out, toJSON(sub))
	}
	c.JSON(http.StatusOK, out)
}

// createSubscription answers 201 for a new subscription and 200 with the existing one when the
// passenger already follows that target (spec 012, decision 3).
func (s *Server) createSubscription(c *gin.Context) {
	targetType, targetID, ok := bindTarget(c)
	if !ok {
		return
	}
	sub, created, err := s.store.CreateSubscription(c.Request.Context(), c.GetString(ctxUserID), targetType, targetID, s.cfg.Now())
	if err != nil {
		s.internalError(c, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	c.JSON(status, toJSON(sub))
}

func (s *Server) updateSubscription(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	targetType, targetID, ok := bindTarget(c)
	if !ok {
		return
	}
	sub, err := s.store.UpdateSubscription(c.Request.Context(), c.GetString(ctxUserID), id, targetType, targetID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(c, http.StatusNotFound, "not_found", "subscription not found")
	case errors.Is(err, store.ErrDuplicate):
		writeError(c, http.StatusConflict, "duplicate_subscription", "you already follow this target")
	case err != nil:
		s.internalError(c, err)
	default:
		c.JSON(http.StatusOK, toJSON(sub))
	}
}

// removeSubscription keeps the row and marks it inactive (MI-07). Another user's id answers 404,
// like an unknown id, so nothing leaks about other passengers.
func (s *Server) removeSubscription(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	err := s.store.RemoveSubscription(c.Request.Context(), c.GetString(ctxUserID), id, s.cfg.Now())
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(c, http.StatusNotFound, "not_found", "subscription not found")
	case err != nil:
		s.internalError(c, err)
	default:
		c.Status(http.StatusNoContent)
	}
}

func (s *Server) internalError(c *gin.Context, err error) {
	_ = c.Error(err)
	writeError(c, http.StatusInternalServerError, "internal_error", "unexpected error")
}
