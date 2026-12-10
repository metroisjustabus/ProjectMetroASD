package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

func (h *Auth) staffRead(c *gin.Context) {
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
	if !h.touch(c, &session) {
		c.Abort()
		return
	}
	c.Next()
}

func (h *Auth) registerNetworkManagement(router *gin.RouterGroup) {
	// FR2-FR4: public catalog endpoints remain independent of the administrative role.
	group := router.Group("/staff/network", noStore, h.authAvailable)
	group.GET("/lines", h.staffRead, func(c *gin.Context) {
		data, err := h.store.Lines(c.Request.Context())
		networkResult(c, 200, data, err)
	})
	group.POST("/lines", h.staffMutation, h.saveLine)
	group.PUT("/lines/:id", h.staffMutation, h.saveLine)
	group.GET("/stops", h.staffRead, func(c *gin.Context) {
		data, err := h.store.AdminStops(c.Request.Context())
		networkResult(c, 200, data, err)
	})
	group.POST("/stops", h.staffMutation, h.saveStop)
	group.PUT("/stops/:id", h.staffMutation, h.saveStop)
	group.GET("/lines/:id/route", h.staffRead, func(c *gin.Context) {
		data, err := h.store.AdminRoute(c.Request.Context(), c.Param("id"), h.now())
		networkResult(c, 200, data, err)
	})
	group.PUT("/lines/:id/route", h.staffMutation, h.saveRoute)
	group.GET("/schedules", h.staffRead, func(c *gin.Context) {
		data, err := h.store.AdminSchedules(c.Request.Context(), c.Query("line_id"), h.now())
		networkResult(c, 200, data, err)
	})
	group.POST("/schedules", h.staffMutation, h.saveSchedule)
	group.PUT("/schedules/:id", h.staffMutation, h.saveSchedule)
	group.GET("/calendar", h.staffRead, func(c *gin.Context) {
		data, err := h.store.AdminCalendar(c.Request.Context(), h.now())
		networkResult(c, 200, data, err)
	})
	group.POST("/exceptions", h.staffMutation, h.saveException)
	group.PUT("/exceptions/:id", h.staffMutation, h.saveException)
}

func networkResult(c *gin.Context, status int, data any, err error) {
	switch {
	case err == nil:
		c.JSON(status, data)
	case errors.Is(err, store.ErrNotFound):
		writeError(c, 404, "not_found", "Network resource not found")
	case errors.Is(err, store.ErrNetworkInput):
		writeError(c, 400, "invalid_input", err.Error())
	case errors.Is(err, store.ErrNetworkConflict):
		writeError(c, 409, "network_conflict", err.Error())
	default:
		_ = c.Error(err)
		writeError(c, 500, "internal_error", "Could not update or read the network")
	}
}

// FR2-FR4: require explicit properties on updates; missing active never means retire.
func decodeNetworkRequest(c *gin.Context, input any, required ...string) bool {
	invalid := func() bool {
		writeError(c, 400, "invalid_input", "Send one JSON object with all required fields")
		return false
	}
	if !jsonContentType(c) {
		return invalid()
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32<<10)
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return invalid()
	}
	var fields map[string]json.RawMessage
	if err = json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return invalid()
	}
	for _, key := range required {
		v, ok := fields[key]
		if !ok || bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return invalid()
		}
	}
	// The required time for each occurrence cannot be inferred from a missing field.
	if stops, ok := fields["stops"]; ok {
		var items []map[string]json.RawMessage
		if json.Unmarshal(stops, &items) != nil {
			return invalid()
		}
		for _, item := range items {
			v, ok := item["minutes_from_previous"]
			if !ok || bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
				return invalid()
			}
		}
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(input); err != nil {
		return invalid()
	}
	return true
}

func mutationStatus(c *gin.Context) int {
	if c.Request.Method == http.MethodPost {
		return 201
	}
	return 200
}
func (h *Auth) saveLine(c *gin.Context) {
	var input store.LineInput
	if !decodeNetworkRequest(c, &input, "name", "color", "is_active") {
		return
	}
	data, err := h.store.SaveLine(c.Request.Context(), c.Param("id"), input, h.now())
	networkResult(c, mutationStatus(c), data, err)
}
func (h *Auth) saveStop(c *gin.Context) {
	var input store.StopInput
	if !decodeNetworkRequest(c, &input, "name", "zone", "is_active") {
		return
	}
	data, err := h.store.SaveStop(c.Request.Context(), c.Param("id"), input, h.now())
	networkResult(c, mutationStatus(c), data, err)
}
func (h *Auth) saveRoute(c *gin.Context) {
	var input store.RouteInput
	if !decodeNetworkRequest(c, &input, "valid_from", "stops") {
		return
	}
	data, err := h.store.SaveRoute(c.Request.Context(), c.Param("id"), input, h.now())
	networkResult(c, 200, data, err)
}
func (h *Auth) saveSchedule(c *gin.Context) {
	var input store.ScheduleInput
	if !decodeNetworkRequest(c, &input, "line_id", "day_type_id", "departure_time", "direction", "max_capacity", "valid_from", "is_active") {
		return
	}
	data, err := h.store.SaveSchedule(c.Request.Context(), c.Param("id"), input, h.now())
	networkResult(c, mutationStatus(c), data, err)
}
func (h *Auth) saveException(c *gin.Context) {
	var input store.ExceptionInput
	if !decodeNetworkRequest(c, &input, "date", "day_type_id", "reason", "is_active") {
		return
	}
	data, err := h.store.SaveException(c.Request.Context(), c.Param("id"), input, h.now())
	networkResult(c, mutationStatus(c), data, err)
}
