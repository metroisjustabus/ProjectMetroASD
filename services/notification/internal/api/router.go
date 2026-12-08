package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jlduni/projectmetroasd/services/notification/internal/store"
)

// Config holds what the HTTP layer needs. Now and BrokerState are injectable for tests.
type Config struct {
	JWTSecret   []byte
	Logger      *slog.Logger
	Now         func() time.Time
	BrokerState func() string // "connected", "disconnected" or "disabled" (spec 011)
	// DeadLetterCount returns the DLQ depth; ok false when unknown (broker down or disabled).
	DeadLetterCount func() (count int, ok bool) // spec 014, FT-10
}

// Server holds the dependencies of the handlers.
type Server struct {
	store *store.Store
	cfg   Config
}

// NewRouter builds the Gin engine with every Notification route (contracts/openapi/notification.yaml).
func NewRouter(st *store.Store, cfg Config) *gin.Engine {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	if cfg.BrokerState == nil {
		cfg.BrokerState = func() string { return "disabled" }
	}
	if cfg.DeadLetterCount == nil {
		cfg.DeadLetterCount = func() (int, bool) { return 0, false }
	}
	s := &Server{store: st, cfg: cfg}

	r := gin.New()
	r.Use(requestLogger(cfg.Logger), gin.CustomRecovery(func(c *gin.Context, _ any) {
		writeError(c, http.StatusInternalServerError, "internal_error", "unexpected error")
	}))

	r.GET("/health", s.health)

	// FR18, FR19: personal data, so every route needs a PASSENGER token (spec 012, decision 2).
	passenger := r.Group("/api", s.authenticate, requireRole(RolePassenger))
	passenger.GET("/subscriptions", s.listSubscriptions)
	passenger.POST("/subscriptions", s.createSubscription)
	passenger.PUT("/subscriptions/:id", s.updateSubscription)
	passenger.DELETE("/subscriptions/:id", s.removeSubscription)
	passenger.GET("/preferences", s.getPreferences)
	passenger.PUT("/preferences", s.savePreferences)
	passenger.GET("/notifications", s.listNotifications) // spec 013, MAT-06

	return r
}

// health answers 503 if the database does not answer, otherwise 200 with the broker state, which
// is informational only: a broker outage never makes the service look dead (NFR1, NFR7). It also
// shows what needs attention (spec 014, FT-10): notifications waiting for delivery, deliveries
// given up and, when the broker is reachable, messages in the DLQ.
func (s *Server) health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
		return
	}
	pending, givenUp, err := s.store.DeliveryCounts(ctx)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
		return
	}
	body := gin.H{"status": "ok", "broker": s.cfg.BrokerState(),
		"pending_notifications": pending, "failed_deliveries": givenUp}
	if n, ok := s.cfg.DeadLetterCount(); ok {
		body["dlq_messages"] = n
	}
	c.JSON(http.StatusOK, body)
}

func writeError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": code, "message": message})
}
