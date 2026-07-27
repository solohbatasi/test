package middleware

import "github.com/gin-gonic/gin"

const (
	requestIDKey = "request_id"
	userIDKey    = "authenticated_user_id"
)

func AuthenticatedUserID(c *gin.Context) string {
	value, _ := c.Get(userIDKey)
	id, _ := value.(string)
	return id
}

// SetAuthenticatedUserID is intended for authentication adapters in Phase 2.
func SetAuthenticatedUserID(c *gin.Context, id string) { c.Set(userIDKey, id) }
