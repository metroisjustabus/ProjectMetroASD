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
	"github.com/jlduni/projectmetroasd/services/core/internal/events"
	"github.com/jlduni/projectmetroasd/services/core/internal/store"
)

func newRouter(network *store.Store) (*gin.Engine, error) {
	router, err := api.NewRouter(pingableReader{
		TripReader: store.NewSQLiteTripReader(network),
		db:         network,
	}, slog.Default())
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

func openNetwork(ctx context.Context, demo bool) (*store.Store, func(), error) {
	now := time.Now()
	if demo {
		network, cleanup, err := store.OpenDemoTimetable(ctx, now)
		if err != nil {
			return nil, nil, fmt.Errorf("open demo timetable: %w", err)
		}
		slog.Info("Using a temporary timetable demonstration database")
		return network, cleanup, nil
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "core.db"
	}
	network, err := store.Open(ctx, dbPath)
	if err != nil {
		return nil, nil, fmt.Errorf("open Core database: %w", err)
	}
	cleanup := func() { _ = network.Close() }
	if err := network.SeedNetwork(ctx, now); err != nil {
		cleanup()
		return nil, nil, err
	}
	// Spec 018: complete stop timetable from docs/seed/01 for the seeded trips (FR4, FR5).
	if err := network.SeedStopSchedules(ctx); err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("seed stop schedules: %w", err)
	}
	return network, cleanup, nil
}

func run() error {
	ctx := context.Background()
	demo := os.Getenv("NETWORK_TIMETABLE_DEMO") == "1"
	network, closeNetwork, err := openNetwork(ctx, demo)
	if err != nil {
		return err
	}
	defer closeNetwork()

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
		WebOrigin: os.Getenv("AUTH_WEB_ORIGIN"), TicketingURL: os.Getenv("TICKETING_URL"), NotificationURL: os.Getenv("NOTIFICATION_URL"),
		JWTSecret: os.Getenv("JWT_SECRET"),
	}, time.Now)
	if err != nil {
		slog.Warn("Authentication configuration unavailable", "error", err)
		auth, err = api.NewAuth(network, api.AuthSettings{}, time.Now)
		if err != nil {
			return err
		}
	}
	// MI-05: staff accounts come only from server configuration, never from public sign-up.
	if provisionsStaff(os.Getenv("APP_ENV")) {
		email, password := os.Getenv("AUTH_STAFF_EMAIL"), os.Getenv("AUTH_STAFF_PASSWORD")
		if email != "" || password != "" {
			if err := auth.ProvisionStaff(ctx, email, password); err != nil {
				return fmt.Errorf("provision staff: %w", err)
			}
		}
	}
	// Spec 027 (FR9, NFR6): disruption events go to RabbitMQ after each staff change. Without a
	// broker URL the Core still serves everything and publishes nothing (NFR1).
	if brokerURL := os.Getenv("RABBITMQ_URL"); brokerURL != "" {
		publisher := events.NewPublisher(brokerURL, slog.Default())
		defer publisher.Close()
		auth.SetPublisher(publisher)
	} else {
		slog.Warn("RABBITMQ_URL is not set: Core events are not published")
	}
	auth.Register(router.Group("/api"))
	cleanup, cancel := context.WithCancel(ctx)
	defer cancel()
	go auth.CleanupSessions(cleanup)
	if !demo {
		// FR4: advance the Lisbon service window without overwriting published trips.
		go func() {
			ticker := time.NewTicker(time.Hour)
			defer ticker.Stop()
			for {
				select {
				case <-cleanup.Done():
					return
				case now := <-ticker.C:
					if err := network.RefreshServiceWindow(cleanup, now); err != nil {
						slog.Warn("Could not extend service window", "error", err)
					}
				}
			}
		}()
	}

	address := ":" + port
	if demo {
		address = "127.0.0.1" + address
	}
	server := http.Server{
		Addr: address, Handler: router,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 12 * time.Second, IdleTimeout: time.Minute,
	}
	slog.Info("starting core service", "port", port)
	return server.ListenAndServe()
}

// provisionsStaff tells whether this profile creates the account in AUTH_STAFF_*. Production does since
// spec 036 (D5), from its own secrets. An unknown or missing profile creates none.
func provisionsStaff(profile string) bool {
	return profile == "development" || profile == "test" || profile == "production"
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("Core stopped", "error", err)
		os.Exit(1)
	}
}

// pingableReader adds a database health check to the trip reader.
type pingableReader struct {
	store.TripReader
	db *store.Store
}

func (r pingableReader) Ping(ctx context.Context) error {
	return r.db.Ping(ctx)
}
