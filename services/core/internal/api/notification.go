package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// Spec 021 (FR18, FR19): the WebApp reaches Notification through the Core, as it does for
// Ticketing. The Core checks the passenger session (and CSRF on writes), signs a short-lived
// service token and forwards a re-encoded body, so the user id always comes from the session
// (AGENTS.md section 6) and a Notification failure answers 503 without affecting the rest (NFR1).
func (h *Auth) registerNotification(router *gin.RouterGroup) {
	group := router.Group("/notification", noStore, h.authAvailable)
	group.GET("/subscriptions", h.notificationRead("/api/subscriptions"))
	group.POST("/subscriptions", h.follow)
	group.DELETE("/subscriptions/:id", h.unfollow)
	group.GET("/preferences", h.notificationRead("/api/preferences"))
	group.PUT("/preferences", h.savePreferences)
	// Spec 025 (PN-01, FR20): the passenger's own notifications; the user id comes from the session.
	group.GET("/notifications", h.notificationRead("/api/notifications"))
}

func notificationUnavailable(c *gin.Context) {
	writeError(c, http.StatusServiceUnavailable, "notification_unavailable", "Notifications are temporarily unavailable")
}

func (h *Auth) notificationRead(path string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if session, ok := h.requirePassenger(c); ok {
			h.forwardSessionTo(c, h.notification, &session, path, nil, nil, "")
		}
	}
}

// notificationWrite checks the passenger session and CSRF, then forwards body (already re-encoded).
func (h *Auth) notificationWrite(c *gin.Context, path string, input any) {
	session, ok := h.requirePassenger(c)
	if !ok || !h.checkCSRF(c, session) {
		return
	}
	var body []byte
	if input != nil {
		if !decodeAuthRequest(c, input) {
			return
		}
		raw, err := json.Marshal(input)
		if err != nil {
			authFailure(c)
			return
		}
		body = raw
	}
	h.forwardSessionTo(c, h.notification, &session, path, nil, body, "")
}

func (h *Auth) follow(c *gin.Context) {
	var input struct {
		TargetType string `json:"target_type"`
		TargetID   string `json:"target_id"`
	}
	h.notificationWrite(c, "/api/subscriptions", &input)
}

func (h *Auth) unfollow(c *gin.Context) {
	id := c.Param("id")
	if id == "" || strings.ContainsAny(id, "/?#%") {
		writeError(c, http.StatusBadRequest, "invalid_request", "id must be a subscription id")
		return
	}
	h.notificationWrite(c, "/api/subscriptions/"+id, nil)
}

func (h *Auth) savePreferences(c *gin.Context) {
	var input struct {
		NotifyDelays        *bool   `json:"notify_delays"`
		NotifyCancellations *bool   `json:"notify_cancellations"`
		NotifyDiversions    *bool   `json:"notify_diversions"`
		Channel             *string `json:"channel"`
	}
	h.notificationWrite(c, "/api/preferences", &input)
}
