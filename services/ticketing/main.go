// Entry point of the Ticketing & Occupancy service: reads configuration from environment variables,
// initializes the store and routes, and serves GET /health (NFR7) and occupancy endpoints (FR16).
package main

import (
	"log/slog"
	"os"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/api"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/domain"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	thresholds, err := domain.LoadOccupancyThresholdsFromEnv()
	if err != nil {
		logger.Error("invalid occupancy threshold configuration", "error", err)
		os.Exit(1)
	}

	occupancyStore := store.NewMemoryOccupancyStore()
	router, err := api.NewRouter(occupancyStore, thresholds, logger)
	if err != nil {
		logger.Error("failed to initialize router", "error", err)
		os.Exit(1)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "5001"
	}

	logger.Info("starting ticketing service", "port", port)
	if err := router.Run(":" + port); err != nil {
		logger.Error("ticketing service stopped with error", "error", err)
		os.Exit(1)
	}
}
