package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/jlduni/projectmetroasd/services/ticketing/internal/events"
	"github.com/jlduni/projectmetroasd/services/ticketing/internal/store"
)

// EventPublisher sends one event (implemented by *events.Publisher). Nil disables publishing.
type EventPublisher interface {
	Publish(ctx context.Context, eventType string, payload any) (events.Envelope, error)
}

// TripChecker confirms a trip instance with Core (implemented by coreclient.Client).
type TripChecker interface {
	TripExists(ctx context.Context, tripInstanceID string) error
}

// Config holds what the HTTP layer needs. Now is injectable for tests.
type Config struct {
	JWTSecret []byte
	Logger    *slog.Logger
	Now       func() time.Time
	Trips     TripChecker
	// Events publishes TicketPurchased after a purchase commits (spec 024); nil = disabled.
	Events EventPublisher
	// Published, when set, is called after each publish attempt (tests wait on it).
	Published func()
}

// Server holds the dependencies of the handlers.
type Server struct {
	store *store.Store
	cfg   Config
}

// NewRouter builds the Gin engine with every Ticketing route.
func NewRouter(st *store.Store, cfg Config) *gin.Engine {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	s := &Server{store: st, cfg: cfg}

	r := gin.New()
	r.Use(requestLogger(cfg.Logger), gin.CustomRecovery(func(c *gin.Context, _ any) {
		writeError(c, http.StatusInternalServerError, "internal_error", "unexpected error")
	}))

	r.Use(limitBody)

	r.GET("/health", s.health)
	r.GET("/api/ticket-types", s.listTicketTypes)             // public (IN-02)
	r.GET("/api/occupancy", s.listOccupancy)                  // public (FR16)
	r.GET("/api/occupancy/:trip_instance_id", s.getOccupancy) // public (FR16)

	passenger := r.Group("/api", s.authenticate, requireRole(RolePassenger))
	passenger.POST("/tickets", s.purchaseTicket)
	passenger.GET("/tickets/me", s.listMyTickets)

	staff := r.Group("/api", s.authenticate, requireRole(RoleStaff))
	staff.POST("/validations", s.validateTicket)
	staff.GET("/validations", s.listValidations)
	staff.PUT("/occupancy/:trip_instance_id/adjustment", s.setAdjustment)

	return r
}

// maxBodyBytes bounds request bodies; ours are a few hundred bytes.
const maxBodyBytes = 16 << 10

// limitBody makes reading a larger body fail, so the handler answers 400 without buffering it.
func limitBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	c.Next()
}

// health answers 200 while the database is reachable, 503 otherwise (NFR7).
func (s *Server) health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func writeError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": code, "message": message})
}
