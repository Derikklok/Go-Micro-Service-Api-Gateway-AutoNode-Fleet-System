package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		t := time.Now()

		// Before request
		c.Next()

		// After request
		latency := time.Since(t)
		status := c.Writer.Status()

		log.Printf("[GATEWAY] %s %s | %d | %v",
			c.Request.Method,
			c.Request.URL.Path,
			status,
			latency,
		)
	}
}
