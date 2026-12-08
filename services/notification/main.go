// Entry point of the Notification service: reads configuration from environment variables, opens
// its own SQLite database, runs migrations, starts the RabbitMQ consumer, registers routes and
// serves GET /health (NFR7). It must start even when the broker is down (NFR1). Implemented so far:
// GET /health (spec 010) and the event consumer (spec 011).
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

	"github.com/jlduni/projectmetroasd/services/notification/internal/consumer"
)

// brokerDisabled is reported by /health when RABBITMQ_URL is not set.
const brokerDisabled = "disabled"

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// newRouter builds the HTTP routes. brokerState reports the consumer's connection state.
func newRouter(brokerState func() string) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())

	// NFR7, EV-05: always 200 while the process is up; the broker state is informational, so a
	// broker outage never makes the service look dead (NFR1).
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "broker": brokerState()})
	})

	return router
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

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	brokerState := func() string { return brokerDisabled }
	if url := os.Getenv("RABBITMQ_URL"); url != "" {
		// NFR1: the consumer runs in the background and keeps retrying; the HTTP server starts
		// whether or not the broker is reachable.
		c := consumer.New(consumer.DefaultConfig(url), consumer.LogHandler(logger), logger)
		go c.Run(ctx)
		brokerState = c.State
	} else {
		logger.Warn("RABBITMQ_URL is not set: events will not be consumed")
	}

	gin.SetMode(gin.ReleaseMode)
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           newRouter(brokerState),
		ReadHeaderTimeout: 5 * time.Second,
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	logger.Info("notification service listening", "port", port)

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
