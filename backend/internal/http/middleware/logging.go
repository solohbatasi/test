package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kadilabs/kadi-labs/backend/internal/http/response"
	"github.com/kadilabs/kadi-labs/backend/internal/observability"
)

func RequestLogger(logger *slog.Logger, metrics observability.Metrics) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		duration := time.Since(start)
		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		attributes := []any{
			"request_id", response.RequestID(c), "method", c.Request.Method,
			"route", route, "path", c.Request.URL.Path, "status", c.Writer.Status(),
			"duration_ms", duration.Milliseconds(), "client_ip", c.ClientIP(),
		}
		if userID := AuthenticatedUserID(c); userID != "" {
			attributes = append(attributes, "user_id", userID)
		}
		logger.InfoContext(c.Request.Context(), "http request", attributes...)
		metrics.ObserveHTTPRequest(c.Request.Context(), c.Request.Method, route, c.Writer.Status(), duration.Seconds())
	}
}
