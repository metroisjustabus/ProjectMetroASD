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
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/api"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/coreclient"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/events"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/expiry"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/store"
)

// minJWTSecret is the shortest HS256 key accepted, in bytes (AGENTS.md section 6).
const minJWTSecret = 32

// jwtSecret returns the key that verifies the Core's tokens, or nil when it cannot be trusted.
// A short HS256 key can be guessed, and then anyone could sign a STAFF token, so it is refused
// with the same minimum as the Core. Without a key protected endpoints answer 401, while /health
// and public reads keep working (NFR1).
func jwtSecret(raw string, logger *slog.Logger) []byte {
	switch {
	case raw == "":
		logger.Warn("JWT_SECRET is not set: protected endpoints will answer 401")
	case len(raw) < minJWTSecret:
		logger.Error("JWT_SECRET is shorter than 32 bytes: protected endpoints will answer 401")
	default:
		return []byte(raw)
	}
	return nil
}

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

func firstNonEmptyEnv(keys ...string) (string, string, bool) {
	for _, key := range keys {
		if raw := strings.TrimSpace(os.Getenv(key)); raw != "" {
			return key, raw, true
		}
	}
	return "", "", false
}

// occupancyConfig reads DEFAULT_MAX_CAPACITY and configurable medium/full thresholds
// (OCCUPANCY_MEDIUM_THRESHOLD / OCCUPANCY_MEDIUM_PCT, OCCUPANCY_FULL_THRESHOLD / OCCUPANCY_FULL_PCT;
// defaults 80, 50, 90 from AM-06/AM-07).
func occupancyConfig() (store.OccupancyConfig, error) {
	c := store.DefaultOccupancyConfig
	for _, v := range []struct {
		keys []string
		dst  *int
	}{
		{[]string{"DEFAULT_MAX_CAPACITY"}, &c.DefaultMaxCapacity},
		{[]string{"OCCUPANCY_MEDIUM_THRESHOLD", "OCCUPANCY_MEDIUM_PCT"}, &c.Thresholds.MediumPct},
		{[]string{"OCCUPANCY_FULL_THRESHOLD", "OCCUPANCY_FULL_PCT"}, &c.Thresholds.FullPct},
	} {
		key, raw, ok := firstNonEmptyEnv(v.keys...)
		if !ok {
			continue
		}
		n, err := strconv.Atoi(raw)
		if err != nil {
			return c, fmt.Errorf("%s: %w", key, err)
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
	secret := jwtSecret(os.Getenv("JWT_SECRET"), logger)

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

	// Spec 024 (TE-04, NFR1): publishing is optional; without a broker the service still works.
	var apiEvents api.EventPublisher
	var jobEvents expiry.Publisher
	if url := os.Getenv("RABBITMQ_URL"); url != "" {
		publisher := events.NewPublisher(url, logger)
		defer publisher.Close()
		apiEvents, jobEvents = publisher, publisher
	} else {
		logger.Warn("RABBITMQ_URL is not set: TicketPurchased and TicketExpired are not published")
	}

	go expiry.Run(ctx, st, interval, time.Now, logger, jobEvents)

	gin.SetMode(gin.ReleaseMode)
	srv := &http.Server{
		Addr: ":" + port,
		Handler: api.NewRouter(st, api.Config{
			JWTSecret: secret,
			Logger:    logger,
			Trips:     coreclient.New(coreURL),
			Events:    apiEvents,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       time.Minute,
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
