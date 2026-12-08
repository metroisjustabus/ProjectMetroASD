package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/jlduni/projectmetroasd/services/notification/internal/domain"
)

// preferencesInput uses pointers so a missing field is told apart from false (all four are required).
type preferencesInput struct {
	NotifyDelays        *bool   `json:"notify_delays"`
	NotifyCancellations *bool   `json:"notify_cancellations"`
	NotifyDiversions    *bool   `json:"notify_diversions"`
	Channel             *string `json:"channel"`
}

type preferencesJSON struct {
	NotifyDelays        bool   `json:"notify_delays"`
	NotifyCancellations bool   `json:"notify_cancellations"`
	NotifyDiversions    bool   `json:"notify_diversions"`
	Channel             string `json:"channel"`
	IsDefault           bool   `json:"is_default"`
}

func prefsJSON(p domain.Preferences) preferencesJSON {
	return preferencesJSON{NotifyDelays: p.NotifyDelays, NotifyCancellations: p.NotifyCancellations,
		NotifyDiversions: p.NotifyDiversions, Channel: p.Channel, IsDefault: p.IsDefault}
}

func (s *Server) getPreferences(c *gin.Context) {
	p, err := s.store.GetPreferences(c.Request.Context(), c.GetString(ctxUserID))
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, prefsJSON(p))
}

func (s *Server) savePreferences(c *gin.Context) {
	var in preferencesInput
	if !decodeStrict(c, &in) {
		return
	}
	if in.NotifyDelays == nil || in.NotifyCancellations == nil || in.NotifyDiversions == nil || in.Channel == nil {
		writeError(c, http.StatusBadRequest, "invalid_request",
			"notify_delays, notify_cancellations, notify_diversions and channel are all required")
		return
	}
	p := domain.Preferences{NotifyDelays: *in.NotifyDelays, NotifyCancellations: *in.NotifyCancellations,
		NotifyDiversions: *in.NotifyDiversions, Channel: *in.Channel}
	if err := p.Validate(); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	saved, err := s.store.SavePreferences(c.Request.Context(), c.GetString(ctxUserID), p)
	if err != nil {
		s.internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, prefsJSON(saved))
}
