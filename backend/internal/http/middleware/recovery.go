package middleware

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kadilabs/kadi-labs/backend/internal/apperror"
	"github.com/kadilabs/kadi-labs/backend/internal/http/response"
	"github.com/kadilabs/kadi-labs/backend/internal/observability"
)

func Recovery(logger *slog.Logger, monitor observability.ErrorMonitor) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				err := fmt.Errorf("panic recovered: %v", recovered)
				requestID := response.RequestID(c)
				logger.ErrorContext(c.Request.Context(), "panic recovered",
					"request_id", requestID, "method", c.Request.Method, "path", c.Request.URL.Path,
					"error", err,
				)
				monitor.CaptureError(c.Request.Context(), err, map[string]string{"request_id": requestID})
				c.Abort()
				if !c.Writer.Written() {
					response.Error(c, apperror.Internal(err))
				} else {
					c.Status(http.StatusInternalServerError)
				}
			}
		}()
		c.Next()
	}
}
