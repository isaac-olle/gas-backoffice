package middlewares

import (
	"io"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func NewGinLogger(out io.Writer) gin.HandlerFunc {
	logger := log.New(out, "[GIN] ", log.Ltime)
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		route := c.FullPath()
		if route != "/health" {
			logger.Printf("method=%q route=%q status=%d latency=%s",
				c.Request.Method, route, c.Writer.Status(), time.Since(start))
		}
	}
}
