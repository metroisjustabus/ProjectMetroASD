package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/domain"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/store"
)

const maxOccupancyIDs = 100

// occupancyJSON combines the OpenAPI snake_case fields (specs 005) and the camelCase contract
// fields used by the Live Trip Tracking UI (spec 003-m3-live-tracking-ui, FR16).
type occupancyJSON struct {
	TripInstanceID      string                `json:"trip_instance_id"`
	CurrentOccupancy    int                   `json:"current_occupancy"`
	MaxCapacity         int                   `json:"max_capacity"`
	Remaining           int                   `json:"remaining"`
	Status              string                `json:"status"`
	ManualAdjustment    int                   `json:"manual_adjustment"`
	UpdatedAt           *string               `json:"updated_at"`
	CamelTripInstanceID string                `json:"tripInstanceId"`
	CamelCurrent        int                   `json:"currentOccupancy"`
	CamelMaxCapacity    int                   `json:"maxCapacity"`
	OccupancyPercentage int                   `json:"occupancyPercentage"`
	CapacityStatus      domain.CapacityStatus `json:"capacityStatus"`
}

func (s *Server) occupancyThresholds() domain.OccupancyThresholds {
	th := s.store.OccupancyConfig().Thresholds
	t := domain.OccupancyThresholds{
		MediumPercent: th.MediumPct,
		FullPercent:   th.FullPct,
	}
	if err := t.Validate(); err != nil {
		return domain.DefaultOccupancyThresholds()
	}
	return t
}

func (s *Server) toOccupancyJSON(o store.Occupancy) occupancyJSON {
	thresholds := s.occupancyThresholds()
	metrics, err := domain.CalculateOccupancy(o.CurrentOccupancy, o.MaxCapacity, thresholds)
	if err != nil {
		metrics = domain.OccupancyMetrics{
			CurrentOccupancy:    o.CurrentOccupancy,
			MaxCapacity:         o.MaxCapacity,
			OccupancyPercentage: 0,
			CapacityStatus:      domain.CapacityUnavailable,
		}
	}

	out := occupancyJSON{
		TripInstanceID:      o.TripInstanceID,
		CurrentOccupancy:    o.CurrentOccupancy,
		MaxCapacity:         o.MaxCapacity,
		Remaining:           o.Remaining,
		Status:              o.Status,
		ManualAdjustment:    o.ManualAdjustment,
		CamelTripInstanceID: o.TripInstanceID,
		CamelCurrent:        metrics.CurrentOccupancy,
		CamelMaxCapacity:    metrics.MaxCapacity,
		OccupancyPercentage: metrics.OccupancyPercentage,
		CapacityStatus:      metrics.CapacityStatus,
	}
	if o.MaxCapacity <= 0 {
		out.Status = string(domain.CapacityUnavailable)
		out.Remaining = 0
	}
	if o.UpdatedAt != nil {
		ts := o.UpdatedAt.UTC().Format(time.RFC3339)
		out.UpdatedAt = &ts
	}
	return out
}

// getOccupancy implements GET /api/occupancy/{trip_instance_id} (public, FR15, FR16, IN-02).
func (s *Server) getOccupancy(c *gin.Context) {
	tripInstanceID := strings.TrimSpace(c.Param("trip_instance_id"))
	if tripInstanceID == "" {
		writeError(c, http.StatusBadRequest, "invalid_trip_id", "trip_instance_id is required")
		return
	}

	o, err := s.store.GetOccupancy(c.Request.Context(), tripInstanceID)
	if err != nil {
		_ = c.Error(err)
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read occupancy")
		return
	}
	c.JSON(http.StatusOK, s.toOccupancyJSON(o))
}

// listOccupancy implements GET /api/occupancy?trip_instance_id=a,b (public, at most 100 ids).
func (s *Server) listOccupancy(c *gin.Context) {
	var ids []string
	for _, id := range strings.Split(c.Query("trip_instance_id"), ",") {
		if id = strings.TrimSpace(id); id != "" {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 || len(ids) > maxOccupancyIDs {
		writeError(c, http.StatusBadRequest, "invalid_query", "trip_instance_id must list 1 to 100 comma-separated ids")
		return
	}
	list, err := s.store.GetOccupancies(c.Request.Context(), ids)
	if err != nil {
		_ = c.Error(err)
		writeError(c, http.StatusInternalServerError, "internal_error", "could not read occupancy")
		return
	}
	out := make([]occupancyJSON, 0, len(list))
	for _, o := range list {
		out = append(out, s.toOccupancyJSON(o))
	}
	c.JSON(http.StatusOK, out)
}

type adjustmentRequest struct {
	ManualAdjustment *int `json:"manual_adjustment"`
}

// setAdjustment implements PUT /api/occupancy/{trip_instance_id}/adjustment (STAFF, TO-05).
func (s *Server) setAdjustment(c *gin.Context) {
	var req adjustmentRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.ManualAdjustment == nil {
		writeError(c, http.StatusBadRequest, "invalid_body", `body must be {"manual_adjustment": <integer>}`)
		return
	}
	o, err := s.store.SetManualAdjustment(c.Request.Context(), c.Param("trip_instance_id"), *req.ManualAdjustment, s.cfg.Now())
	if err != nil {
		_ = c.Error(err)
		writeError(c, http.StatusInternalServerError, "internal_error", "could not update occupancy")
		return
	}
	c.JSON(http.StatusOK, s.toOccupancyJSON(o))
}
