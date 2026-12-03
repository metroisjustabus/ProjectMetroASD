package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/domain"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/store"
)

// OccupancyResponse is the REST contract for GET /api/occupancy/:tripInstanceId (FR16, design.md).
type OccupancyResponse struct {
	TripInstanceID      string                `json:"tripInstanceId"`
	CurrentOccupancy    int                   `json:"currentOccupancy"`
	MaxCapacity         int                   `json:"maxCapacity"`
	OccupancyPercentage int                   `json:"occupancyPercentage"`
	CapacityStatus      domain.CapacityStatus `json:"capacityStatus"`
}

// ErrorResponse represents a JSON error payload returned by HTTP handlers.
type ErrorResponse struct {
	Error string `json:"error"`
}

// OccupancyHandler serves public trip occupancy queries (FR16, IN-02).
type OccupancyHandler struct {
	store      store.OccupancyReader
	thresholds domain.OccupancyThresholds
	logger     *slog.Logger
}

// NewOccupancyHandler validates dependencies and constructs an OccupancyHandler.
func NewOccupancyHandler(occupancyStore store.OccupancyReader, thresholds domain.OccupancyThresholds, logger *slog.Logger) (*OccupancyHandler, error) {
	if occupancyStore == nil {
		return nil, errors.New("occupancy store must not be nil")
	}
	if err := thresholds.Validate(); err != nil {
		return nil, err
	}
	if logger == nil {
		logger = slog.Default()
	}

	return &OccupancyHandler{
		store:      occupancyStore,
		thresholds: thresholds,
		logger:     logger,
	}, nil
}

// GetTripOccupancy handles GET /api/occupancy/:tripInstanceId (FR16, IN-02).
func (h *OccupancyHandler) GetTripOccupancy(c *gin.Context) {
	tripInstanceID := strings.TrimSpace(c.Param("tripInstanceId"))
	if tripInstanceID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "tripInstanceId is required"})
		return
	}

	record, err := h.store.GetTripOccupancy(c.Request.Context(), tripInstanceID)
	if err != nil {
		if errors.Is(err, store.ErrTripOccupancyNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "trip instance not found"})
			return
		}
		// NFR7: log unexpected storage failures with structured context.
		h.logger.Error("failed to retrieve trip occupancy", "tripInstanceId", tripInstanceID, "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to retrieve trip occupancy"})
		return
	}

	metrics, err := domain.CalculateOccupancy(record.CurrentOccupancy, record.MaxCapacity, h.thresholds)
	if err != nil {
		h.logger.Error("failed to calculate trip occupancy", "tripInstanceId", tripInstanceID, "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to calculate trip occupancy"})
		return
	}

	c.JSON(http.StatusOK, OccupancyResponse{
		TripInstanceID:      record.TripInstanceID,
		CurrentOccupancy:    metrics.CurrentOccupancy,
		MaxCapacity:         metrics.MaxCapacity,
		OccupancyPercentage: metrics.OccupancyPercentage,
		CapacityStatus:      metrics.CapacityStatus,
	})
}
