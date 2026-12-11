package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

type networkAPI struct {
	store *store.Store
}

// RegisterNetwork adds the public Core network endpoints (FR2, FR3, IN-02).
func RegisterNetwork(router *gin.RouterGroup, network *store.Store) {
	handler := networkAPI{store: network}
	router.GET("/lines", handler.lines)
	router.GET("/lines/:line_id/stops", handler.lineStops)
	router.GET("/stops", handler.stops)
	router.GET("/stops/:stop_id", handler.stop)
	router.GET("/stops/:stop_id/schedules", handler.stopTimetable)
	router.GET("/trips", handler.trips)
	router.GET("/trips/:trip_instance_id/stop-schedules", handler.tripStopSchedules)
	router.GET("/trips/:trip_instance_id/disruptions", handler.tripDisruptions)
}

func (h networkAPI) lines(c *gin.Context) {
	lines, err := h.store.Lines(c.Request.Context())
	respond(c, lines, err)
}

func (h networkAPI) lineStops(c *gin.Context) {
	stops, err := h.store.LineStops(c.Request.Context(), c.Param("line_id"))
	respond(c, stops, err)
}

func (h networkAPI) stops(c *gin.Context) {
	stops, err := h.store.Stops(c.Request.Context())
	respond(c, stops, err)
}

func (h networkAPI) stop(c *gin.Context) {
	stop, err := h.store.Stop(c.Request.Context(), c.Param("stop_id"))
	respond(c, stop, err)
}

func (h networkAPI) stopTimetable(c *gin.Context) {
	date := c.Query("date")
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_date", "date must be a valid YYYY-MM-DD service date")
		return
	}
	originID := c.Param("stop_id")
	destinationID, hasDestination := c.GetQuery("destination_stop_id")
	if hasDestination && (strings.TrimSpace(destinationID) == "" || destinationID == originID) {
		writeError(c, http.StatusBadRequest, "invalid_destination", "Choose a destination different from the origin")
		return
	}
	schedule, err := h.store.Timetable(c.Request.Context(), originID, date, destinationID, time.Now())
	respond(c, schedule, err)
}

func (h networkAPI) trips(c *gin.Context) {
	date := c.Query("date")
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_date", "date must be a valid YYYY-MM-DD service date")
		return
	}
	lineID, hasLine := c.GetQuery("line_id")
	if hasLine && strings.TrimSpace(lineID) == "" {
		writeError(c, http.StatusBadRequest, "invalid_line_id", "line_id must not be empty")
		return
	}
	trips, err := h.store.Trips(c.Request.Context(), date, lineID)
	respond(c, trips, err)
}

func (h networkAPI) tripStopSchedules(c *gin.Context) {
	schedules, err := h.store.StopSchedules(c.Request.Context(), c.Param("trip_instance_id"))
	respond(c, schedules, err)
}

func (h networkAPI) tripDisruptions(c *gin.Context) {
	history, err := h.store.Disruptions(c.Request.Context(), c.Param("trip_instance_id"))
	respond(c, history, err)
}

func respond(c *gin.Context, result any, err error) {
	switch {
	case err == nil:
		c.JSON(http.StatusOK, result)
	case errors.Is(err, store.ErrNotFound):
		NotFound(c)
	default:
		requestLogger(c, slog.Default()).ErrorContext(c.Request.Context(), "Core network query failed", "path", c.FullPath(), "error", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read network data")
	}
}

func NotFound(c *gin.Context) {
	writeError(c, http.StatusNotFound, "not_found", "resource not found")
}

func writeError(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": code, "message": message})
}
