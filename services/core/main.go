package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jlduni/projectmetroasd/services/core/internal/api"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

func newRouter(network *store.Store) (*gin.Engine, error) {
	router, err := api.NewRouter(store.NewSQLiteTripReader(network), slog.Default())
	if err != nil {
		return nil, err
	}

	router.GET("/api/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Hello from MetroIsJustABus backend"})
	})

	api.RegisterNetwork(router.Group("/api"), network)

	// TST-05: preserve the frontend fallback and return JSON for unknown API routes.
	router.Static("/assets", "./static/assets")
	router.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == "/api" || strings.HasPrefix(path, "/api/") {
			api.NotFound(c)
			return
		}
		c.File("./static/index.html")
	})

	return router, nil
}

func run() error {
	ctx := context.Background()
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "core.db"
	}
	network, err := store.Open(ctx, dbPath)
	if err != nil {
		return fmt.Errorf("open Core database: %w", err)
	}
	defer network.Close()
	if err := network.SeedNetwork(ctx, time.Now()); err != nil {
		return err
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}
	router, err := newRouter(network)
	if err != nil {
		return err
	}
	slog.Info("starting core service", "port", port)
	return router.Run(":" + port)
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("Core stopped", "error", err)
		os.Exit(1)
	}
}
