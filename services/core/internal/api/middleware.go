package api

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"log/slog"
)

// maxRequestID bounds a caller-supplied ID, so it cannot inflate logs and responses.
const maxRequestID = 128

// RequestIDMiddleware ensures every request has an X-Request-ID header (NFR7).
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID := c.GetHeader("X-Request-ID")
		if reqID == "" || len(reqID) > maxRequestID {
			reqID = uuid.NewString()
		}
		c.Set("request_id", reqID)
		c.Header("X-Request-ID", reqID)
		c.Next()
	}
}

// requestLogger returns logger enriched with the request's ID, so every log
// line of a request carries the same request_id (OB-02).
func requestLogger(c *gin.Context, logger *slog.Logger) *slog.Logger {
	return logger.With("request_id", c.GetString("request_id"))
}
