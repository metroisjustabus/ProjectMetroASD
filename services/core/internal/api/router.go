package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

// pinger is implemented by readers whose backing database can be checked.
type pinger interface {
	Ping(ctx context.Context) error
}

// NewRouter constructs the Core service Gin router with health and public trip tracking routes (NFR7, FR5, IN-02).
func NewRouter(tripStore store.TripReader, logger *slog.Logger) (*gin.Engine, error) {
	if logger == nil {
		logger = slog.Default()
	}

	tripHandler, err := NewTripHandler(tripStore, logger)
	if err != nil {
		return nil, err
	}

	router := gin.New()

	// Apply middlewares in order: Recovery -> RequestID -> Logger
	router.Use(gin.Recovery())
	router.Use(RequestIDMiddleware())
	router.Use(structuredLogger(logger))

	// NFR7 / AGENTS.md §3.5: every service exposes GET /health.
	router.GET("/health", func(c *gin.Context) {
		if p, ok := tripStore.(pinger); ok {
			ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
			defer cancel()
			if err := p.Ping(ctx); err != nil {
				requestLogger(c, logger).Error("health check failed", "error", err)
				c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// IN-02: trip tracking consultation is public and does not require authentication.
	router.GET("/api/trips/:trip_instance_id", tripHandler.GetTripByID)

	return router, nil
}

func structuredLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		// Extract request_id from context (set by RequestIDMiddleware)
		reqID, _ := c.Get("request_id")

		logger.Info("http request",
			"request_id", reqID,
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"durationMs", time.Since(start).Milliseconds(),
		)
	}
}
