package api

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/domain"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/store"
)

// NewRouter constructs the Gin HTTP router for the Ticketing & Occupancy service (NFR7, FR16).
func NewRouter(occupancyStore store.OccupancyReader, thresholds domain.OccupancyThresholds, logger *slog.Logger) (*gin.Engine, error) {
	if logger == nil {
		logger = slog.Default()
	}

	occupancyHandler, err := NewOccupancyHandler(occupancyStore, thresholds, logger)
	if err != nil {
		return nil, err
	}

	router := gin.New()
	router.Use(gin.Recovery(), structuredLogger(logger))

	// NFR7 / AGENTS.md §3.5: every service exposes GET /health.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// IN-02: trip capacity consultation is public and does not require authentication.
	router.GET("/api/occupancy/:tripInstanceId", occupancyHandler.GetTripOccupancy)

	return router, nil
}

func structuredLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.Info("http request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"durationMs", time.Since(start).Milliseconds(),
		)
	}
}
