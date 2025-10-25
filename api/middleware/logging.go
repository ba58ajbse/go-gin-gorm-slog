package middleware

import (
	"net/http"
	"time"

	"log/slog"

	"github.com/gin-gonic/gin"
)

// SlogMiddleware returns a Gin middleware that logs incoming requests using slog.
// It logs method, path, status, latency, client_ip and optionally error messages.
func Logging(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		method := c.Request.Method
		path := c.Request.URL.Path
		clientIP := c.ClientIP()

		attrs := []any{"method", method, "path", path, "client_ip", clientIP}
		newLogger := logger.With(attrs...)
		slog.SetDefault(newLogger)
		slog.Info("start request")

		c.Next()

		status := c.Writer.Status()
		latency := time.Since(start)
		if status >= http.StatusBadRequest {
			slog.Error("end request", "latency", latency, "status", status)
			return
		}
		slog.Info("end request", "latency", latency, "status", status)
	}
}
