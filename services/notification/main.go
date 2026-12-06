// Entry point of the Notification service: reads configuration from environment variables, opens
// its own SQLite database, runs migrations, starts the RabbitMQ consumer, registers routes and
// serves GET /health (NFR7). It must start even when the broker is down (NFR1). For now only
// GET /health is implemented (spec 010).
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func newRouter() *gin.Engine {
	router := gin.Default()

	// NFR7: health endpoint used by Docker, CI and the CD deploy check.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return router
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}
	if err := newRouter().Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
