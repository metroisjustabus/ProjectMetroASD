// Entry point of the Ticketing & Occupancy service: reads configuration from environment variables,
// opens its own SQLite database, runs migrations and the ticket type seed, registers routes,
// starts the ticket expiry job (FR12) and serves GET /health (NFR7). Trip instances are
// confirmed with Core at CORE_URL (NFR2).
// It starts without Core, Notification or RabbitMQ (NFR1).
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/api"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/coreclient"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/expiry"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/store"
)

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// parseInterval accepts a Go duration ("60s", "1m") or a number of seconds ("60").
func parseInterval(v string) (time.Duration, error) {
	if n, err := strconv.Atoi(v); err == nil {
		v = strconv.Itoa(n) + "s"
	}
	d, err := time.ParseDuration(v)
	if err == nil && d <= 0 {
		err = errors.New("interval must be positive")
	}
	return d, err
}

// occupancyConfig reads DEFAULT_MAX_CAPACITY, OCCUPANCY_MEDIUM_PCT and OCCUPANCY_FULL_PCT
// (spec 005; defaults 80, 50, 90 from AM-06/AM-07).
func occupancyConfig() (store.OccupancyConfig, error) {
	c := store.DefaultOccupancyConfig
	for _, v := range []struct {
		key string
		dst *int
	}{
		{"DEFAULT_MAX_CAPACITY", &c.DefaultMaxCapacity},
		{"OCCUPANCY_MEDIUM_PCT", &c.Thresholds.MediumPct},
		{"OCCUPANCY_FULL_PCT", &c.Thresholds.FullPct},
	} {
		raw := os.Getenv(v.key)
		if raw == "" {
			continue
		}
		n, err := strconv.Atoi(raw)
		if err != nil {
			return c, fmt.Errorf("%s: %w", v.key, err)
		}
		*v.dst = n
	}
	if c.DefaultMaxCapacity <= 0 {
		return c, errors.New("DEFAULT_MAX_CAPACITY must be positive")
	}
	return c, c.Thresholds.Check()
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	if err := run(logger); err != nil {
		logger.Error("ticketing service stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	port := getenv("PORT", "5001")
	dbPath := getenv("DB_PATH", "ticketing.db")
	interval, err := parseInterval(getenv("EXPIRY_INTERVAL", "60s"))
	if err != nil {
		return err
	}
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		// Public endpoints keep working; protected ones answer 401 until a secret is set.
		logger.Warn("JWT_SECRET is not set: protected endpoints will answer 401")
	}

	coreURL := os.Getenv("CORE_URL")
	if coreURL == "" {
		// NFR1: start anyway; validations only succeed for trips already cached.
		logger.Warn("CORE_URL is not set: validations can only use trips confirmed before")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, dbPath)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.SeedTicketTypes(ctx); err != nil {
		return err
	}
	occ, err := occupancyConfig()
	if err != nil {
		return err
	}
	st.SetOccupancyConfig(occ)

	go expiry.Run(ctx, st, interval, time.Now, logger)

	gin.SetMode(gin.ReleaseMode)
	srv := &http.Server{
		Addr: ":" + port,
		Handler: api.NewRouter(st, api.Config{
			JWTSecret: []byte(secret),
			Logger:    logger,
			Trips:     coreclient.New(coreURL),
		}),
		ReadHeaderTimeout: 5 * time.Second,
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	logger.Info("ticketing service listening", "port", port, "db_path", dbPath, "expiry_interval", interval.String())

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
