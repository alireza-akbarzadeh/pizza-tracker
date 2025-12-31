package main

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		c.Next() // Process request

		status := c.Writer.Status()
		latency := time.Since(start)

		if status >= 400 {
			slog.Error("❌ Request Failed", "status", status, "path", path, "latency", latency)
		} else {
			slog.Info("🚀 Request Success", "status", status, "path", path, "latency", latency)
		}
	}
}
