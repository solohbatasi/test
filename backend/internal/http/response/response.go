package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kadilabs/kadi-labs/backend/internal/apperror"
)

type Success struct {
	Data      any    `json:"data"`
	Meta      any    `json:"meta,omitempty"`
	RequestID string `json:"request_id"`
}

type ErrorDetail struct {
	Code    apperror.Code       `json:"code"`
	Message string              `json:"message"`
	Fields  map[string][]string `json:"fields,omitempty"`
}

type Failure struct {
	Error     ErrorDetail `json:"error"`
	RequestID string      `json:"request_id"`
}

func JSON(c *gin.Context, status int, data, meta any) {
	c.JSON(status, Success{
		Data: data, Meta: meta, RequestID: RequestID(c),
	})
}

func Error(c *gin.Context, err *apperror.Error) {
	c.JSON(err.Status, Failure{
		Error:     ErrorDetail{Code: err.Code, Message: err.Message, Fields: err.Fields},
		RequestID: RequestID(c),
	})
}

func RequestID(c *gin.Context) string {
	if value, exists := c.Get("request_id"); exists {
		if requestID, ok := value.(string); ok {
			return requestID
		}
	}
	return ""
}

func NoContent(c *gin.Context) { c.Status(http.StatusNoContent) }
