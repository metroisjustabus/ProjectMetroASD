package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jlduni/projectmetroasd/services/core/internal/domain"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

// ErrorResponse represents a JSON error payload returned by HTTP handlers.
type ErrorResponse struct {
	Error string `json:"error"`
}

// TripHandler serves public dated trip tracking queries (FR5, IN-02).
type TripHandler struct {
	store  store.TripReader
	logger *slog.Logger
}

// NewTripHandler validates dependencies and constructs a TripHandler.
func NewTripHandler(tripStore store.TripReader, logger *slog.Logger) (*TripHandler, error) {
	if tripStore == nil {
		return nil, errors.New("trip store must not be nil")
	}
	if logger == nil {
		logger = slog.Default()
	}

	return &TripHandler{
		store:  tripStore,
		logger: logger,
	}, nil
}

// GetTripByID handles GET /api/trips/:trip_instance_id and returns the projected stop timeline in UTC (FR5, IN-02).
func (h *TripHandler) GetTripByID(c *gin.Context) {
	tripInstanceID := strings.TrimSpace(c.Param("trip_instance_id"))
	if tripInstanceID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "trip_instance_id is required"})
		return
	}

	trip, err := h.store.GetTripInstance(c.Request.Context(), tripInstanceID)
	if err != nil {
		if errors.Is(err, store.ErrTripNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "trip instance not found"})
			return
		}
		// NFR7: log unexpected storage failures with structured context.
		requestLogger(c, h.logger).Error("failed to retrieve trip instance", "trip_instance_id", tripInstanceID, "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to retrieve trip instance"})
		return
	}

	disruptions, err := h.store.ListActiveDisruptions(c.Request.Context())
	if err != nil {
		requestLogger(c, h.logger).Error("failed to retrieve active disruptions", "trip_instance_id", tripInstanceID, "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to retrieve trip disruptions"})
		return
	}

	projected := domain.ProjectTrip(trip, disruptions)
	c.JSON(http.StatusOK, projected)
}
