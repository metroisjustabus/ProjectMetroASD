package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jlduni/projectmetroasd/services/core/internal/api"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

func newRouter() *gin.Engine {
	return newRouterWithLogger(slog.Default())
}

func newRouterWithLogger(logger *slog.Logger) *gin.Engine {
	tripStore := store.NewMemoryTripStore(nil, nil)
	router, err := api.NewRouter(tripStore, logger)
	if err != nil {
		panic(err)
	}

	router.GET("/api/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Hello from MetroIsJustABus backend"})
	})

	// TST-05: preserve the production frontend and fallback routes covered by smoke tests.
	router.Static("/assets", "./static/assets")
	router.NoRoute(func(c *gin.Context) {
		c.File("./static/index.html")
	})

	return router
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	router := newRouterWithLogger(logger)

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}
	logger.Info("starting core service", "port", port)
	if err := router.Run(":" + port); err != nil {
		logger.Error("core service stopped with error", "error", err)
		os.Exit(1)
	}
}
