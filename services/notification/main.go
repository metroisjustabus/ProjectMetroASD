// Entry point of the Notification service: reads configuration from environment variables, opens
// its own SQLite database, runs migrations, starts the RabbitMQ consumer, registers routes and
// serves GET /health (NFR7). It must start even when the broker is down (NFR1). Implemented so far:
// /health (spec 010), the event consumer (spec 011), subscriptions and preferences (spec 012),
// matching and deduplication of notifications (spec 013), retries, resending and failure counts
// (spec 014).
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jlduni/projectmetroasd/services/notification/internal/api"
	"github.com/jlduni/projectmetroasd/services/notification/internal/consumer"
	"github.com/jlduni/projectmetroasd/services/notification/internal/delivery"
	"github.com/jlduni/projectmetroasd/services/notification/internal/domain"
	"github.com/jlduni/projectmetroasd/services/notification/internal/matcher"
	"github.com/jlduni/projectmetroasd/services/notification/internal/store"
)

// brokerDisabled is reported by /health when RABBITMQ_URL is not set.
const brokerDisabled = "disabled"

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

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	if err := run(logger); err != nil {
		logger.Error("notification service stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	port := getenv("PORT", "8082")
	dbPath := getenv("DB_PATH", "notification.db")
	secret := jwtSecret(os.Getenv("JWT_SECRET"), logger)
	// Spec 014, decision 4: simulated email failures, to demonstrate retries. Default 0.
	failureRate, err := delivery.ParseFailureRate(os.Getenv("EMAIL_FAILURE_RATE"))
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, dbPath)
	if err != nil {
		return err
	}
	defer st.Close()

	// Spec 014: delivery per channel; failed deliveries are retried by the resender, which runs
	// whether or not the broker is up (NFR1).
	dispatcher := delivery.NewDispatcher(st, map[string]delivery.Sender{
		domain.ChannelInApp: delivery.InApp{},
		domain.ChannelEmail: delivery.Email{FailureRate: failureRate, Logger: logger},
	}, logger, nil)
	go (&delivery.Resender{Store: st, Dispatcher: dispatcher, Logger: logger}).Run(ctx)
	if failureRate > 0 {
		logger.Warn("simulated email failures enabled", "email_failure_rate", failureRate)
	}

	brokerState := func() string { return brokerDisabled }
	var deadLetterCount func() (int, bool)
	if url := os.Getenv("RABBITMQ_URL"); url != "" {
		// NFR1: the consumer runs in the background and keeps retrying; the HTTP server starts
		// whether or not the broker is reachable.
		// Spec 013: the matcher turns events into notifications.
		c := consumer.New(consumer.DefaultConfig(url), matcher.New(st, dispatcher, logger, nil), logger)
		go c.Run(ctx)
		brokerState = c.State
		deadLetterCount = c.DeadLetterCount
	} else {
		logger.Warn("RABBITMQ_URL is not set: events will not be consumed")
	}

	gin.SetMode(gin.ReleaseMode)
	srv := &http.Server{
		Addr: ":" + port,
		Handler: api.NewRouter(st, api.Config{
			JWTSecret:       secret,
			Logger:          logger,
			BrokerState:     brokerState,
			DeadLetterCount: deadLetterCount,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       time.Minute,
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	logger.Info("notification service listening", "port", port, "db_path", dbPath)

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
