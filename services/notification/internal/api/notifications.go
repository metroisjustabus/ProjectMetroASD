package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// notificationsLimit caps the list; enough for the app and the demo.
const notificationsLimit = 100

type notificationJSON struct {
	ID           string `json:"id"`
	DisruptionID string `json:"disruption_id"`
	Type         string `json:"type"` // spec 015, WN-01
	Title        string `json:"title"`
	Message      string `json:"message"`
	Channel      string `json:"channel"`
	Status       string `json:"status"`
	CreatedAt    string `json:"created_at"`
}

// listNotifications returns the caller's notifications, newest first (spec 013, MAT-06).
func (s *Server) listNotifications(c *gin.Context) {
	list, err := s.store.ListNotifications(c.Request.Context(), c.GetString(ctxUserID), notificationsLimit)
	if err != nil {
		s.internalError(c, err)
		return
	}
	out := make([]notificationJSON, 0, len(list))
	for _, n := range list {
		out = append(out, notificationJSON{ID: n.ID, DisruptionID: n.DisruptionID, Type: n.Type(), Title: n.Title,
			Message: n.Message, Channel: n.Channel, Status: n.Status, CreatedAt: n.CreatedAt})
	}
	c.JSON(http.StatusOK, out)
}
