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
	var trusted []string
	if raw := strings.TrimSpace(os.Getenv("AUTH_TRUSTED_PROXIES")); raw != "" {
		trusted = strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ' ' })
	}
	if err := router.SetTrustedProxies(trusted); err != nil {
		slog.Warn("Invalid trusted proxy configuration")
		_ = router.SetTrustedProxies(nil)
	}
	auth, err := api.NewAuth(network, api.AuthSettings{
		WebOrigin: os.Getenv("AUTH_WEB_ORIGIN"), TicketingURL: os.Getenv("TICKETING_URL"),
		JWTSecret: os.Getenv("JWT_SECRET"),
	}, time.Now)
	if err != nil {
		slog.Warn("Authentication configuration unavailable", "error", err)
		auth, err = api.NewAuth(network, api.AuthSettings{}, time.Now)
		if err != nil {
			return err
		}
	}
	if profile := os.Getenv("APP_ENV"); profile == "development" || profile == "test" {
		email, password := os.Getenv("AUTH_STAFF_EMAIL"), os.Getenv("AUTH_STAFF_PASSWORD")
		if email != "" || password != "" {
			if err := auth.ProvisionTestStaff(ctx, email, password); err != nil {
				return fmt.Errorf("provision development staff: %w", err)
			}
		}
	}
	auth.Register(router.Group("/api"))
	cleanup, cancel := context.WithCancel(ctx)
	defer cancel()
	go auth.CleanupSessions(cleanup)

	server := http.Server{
		Addr: ":" + port, Handler: router,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 12 * time.Second, IdleTimeout: time.Minute,
	}
	slog.Info("starting core service", "port", port)
	return server.ListenAndServe()
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("Core stopped", "error", err)
		os.Exit(1)
	}
}
