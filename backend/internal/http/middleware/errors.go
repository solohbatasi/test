package middleware

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/kadilabs/kadi-labs/backend/internal/apperror"
	"github.com/kadilabs/kadi-labs/backend/internal/http/response"
)

func ErrorHandler(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if c.Writer.Written() || len(c.Errors) == 0 {
			return
		}
		err := apperror.From(c.Errors.Last().Err)
		if err.Code == apperror.CodeInternal {
			logger.ErrorContext(c.Request.Context(), "request failed",
				"request_id", response.RequestID(c), "error", err.Internal)
		}
		response.Error(c, err)
	}
}
