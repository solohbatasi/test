package middleware

import (
	"context"
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kadilabs/kadi-labs/backend/internal/apperror"
	"github.com/kadilabs/kadi-labs/backend/internal/http/response"
)

type Principal struct {
	UserID      string
	Permissions map[string]struct{}
	Roles       []string
}

func RequireAnyPermission(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		value, exists := c.Get("principal")
		principal, ok := value.(*Principal)
		if !exists || !ok {
			response.Error(c, apperror.Unauthorized())
			c.Abort()
			return
		}
		for _, permission := range permissions {
			if _, allowed := principal.Permissions[permission]; allowed {
				c.Next()
				return
			}
		}
		response.Error(c, apperror.Forbidden())
		c.Abort()
	}
}

func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		value, exists := c.Get("principal")
		principal, ok := value.(*Principal)
		if !exists || !ok {
			response.Error(c, apperror.Unauthorized())
			c.Abort()
			return
		}
		for _, current := range principal.Roles {
			if current == role {
				c.Next()
				return
			}
		}
		response.Error(c, apperror.Forbidden())
		c.Abort()
	}
}

func RequireOwnerOrPermission(ownerID func(*gin.Context) string, permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		value, exists := c.Get("principal")
		principal, ok := value.(*Principal)
		if !exists || !ok {
			response.Error(c, apperror.Unauthorized())
			c.Abort()
			return
		}
		if principal.UserID == ownerID(c) {
			c.Next()
			return
		}
		if _, allowed := principal.Permissions[permission]; allowed {
			c.Next()
			return
		}
		response.Error(c, apperror.Forbidden())
		c.Abort()
	}
}

type Authenticator interface {
	Authenticate(context.Context, *http.Request) (*Principal, error)
}

func Authentication(authenticator Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		if authenticator == nil {
			response.Error(c, apperror.Unauthorized())
			c.Abort()
			return
		}
		principal, err := authenticator.Authenticate(c.Request.Context(), c.Request)
		if err != nil || principal == nil || principal.UserID == "" {
			response.Error(c, apperror.Unauthorized())
			c.Abort()
			return
		}
		c.Set("principal", principal)
		SetAuthenticatedUserID(c, principal.UserID)
		c.Next()
	}
}

func RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		value, exists := c.Get("principal")
		principal, ok := value.(*Principal)
		if !exists || !ok {
			response.Error(c, apperror.Unauthorized())
			c.Abort()
			return
		}
		if _, allowed := principal.Permissions[permission]; !allowed {
			response.Error(c, apperror.Forbidden())
			c.Abort()
			return
		}
		c.Next()
	}
}

func CSRF(headerName string, expectedToken func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
			c.Next()
			return
		}
		expected := expectedToken(c)
		actual := c.GetHeader(headerName)
		if expected == "" || len(expected) != len(actual) ||
			subtle.ConstantTimeCompare([]byte(expected), []byte(actual)) != 1 {
			response.Error(c, apperror.Forbidden())
			c.Abort()
			return
		}
		c.Next()
	}
}
