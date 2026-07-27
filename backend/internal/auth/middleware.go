package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kadilabs/kadi-labs/backend/internal/apperror"
	"github.com/kadilabs/kadi-labs/backend/internal/http/middleware"
	"github.com/kadilabs/kadi-labs/backend/internal/http/response"
)

const SessionContextKey = "auth_session"

func Middleware(service *Service, cookieName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(cookieName)
		if err != nil {
			response.Error(c, apperror.Unauthorized())
			c.Abort()
			return
		}
		session, err := service.Authenticate(c.Request.Context(), token)
		if err != nil {
			response.Error(c, apperror.Unauthorized())
			c.Abort()
			return
		}
		c.Set(SessionContextKey, session)
		permissions := make(map[string]struct{}, len(session.User.Permissions))
		for _, permission := range session.User.Permissions {
			permissions[permission] = struct{}{}
		}
		middleware.SetAuthenticatedUserID(c, session.User.ID)
		c.Set("principal", &middleware.Principal{UserID: session.User.ID, Permissions: permissions, Roles: session.User.Roles})
		c.Next()
	}
}
func RequireCSRF(service *Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead || c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}
		session, ok := CurrentSession(c)
		if !ok || !service.ValidateCSRF(session, c.GetHeader("X-CSRF-Token")) {
			response.Error(c, apperror.Forbidden())
			c.Abort()
			return
		}
		c.Next()
	}
}
func CurrentSession(c *gin.Context) (Session, bool) {
	v, ok := c.Get(SessionContextKey)
	s, valid := v.(Session)
	return s, ok && valid
}
