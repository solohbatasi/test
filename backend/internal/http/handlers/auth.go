package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/kadilabs/kadi-labs/backend/internal/apperror"
	authdomain "github.com/kadilabs/kadi-labs/backend/internal/auth"
	"github.com/kadilabs/kadi-labs/backend/internal/config"
	"github.com/kadilabs/kadi-labs/backend/internal/http/response"
	"github.com/kadilabs/kadi-labs/backend/internal/http/validation"
)

type ResetNotifier interface {
	SendPasswordReset(context.Context, string, string) error
}
type Auth struct {
	service  *authdomain.Service
	cfg      config.Config
	notifier ResetNotifier
}

func NewAuth(service *authdomain.Service, cfg config.Config, notifier ResetNotifier) *Auth {
	return &Auth{service: service, cfg: cfg, notifier: notifier}
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email,max=320"`
	Password string `json:"password" binding:"required,max=1024"`
}
type passwordRequest struct {
	Password string `json:"password" binding:"required,min=12,max=1024"`
}
type resetRequest struct {
	Token    string `json:"token" binding:"required,max=256"`
	Password string `json:"password" binding:"required,min=12,max=1024"`
}
type changeRequest struct {
	CurrentPassword string `json:"current_password" binding:"required,max=1024"`
	NewPassword     string `json:"new_password" binding:"required,min=12,max=1024"`
}

func (h *Auth) Login(c *gin.Context) {
	var req loginRequest
	if e := validation.BindJSON(c, &req); e != nil {
		response.Error(c, e)
		return
	}
	result, err := h.service.Login(c.Request.Context(), req.Email, req.Password, authdomain.ClientIP(c.Request), c.Request.UserAgent())
	if err != nil {
		if errors.Is(err, authdomain.ErrThrottled) {
			response.Error(c, apperror.RateLimited())
		} else {
			response.Error(c, apperror.New(apperror.CodeUnauthorized, "The email or password is incorrect.", http.StatusUnauthorized))
		}
		return
	}
	h.setCookie(c, result.Token, int(h.cfg.Session.TTL.Seconds()))
	h.setCSRFCookie(c, result.CSRF, int(h.cfg.Session.TTL.Seconds()))
	response.JSON(c, http.StatusOK, gin.H{"user": publicUser(result.User), "csrf_token": result.CSRF, "expires_at": result.ExpiresAt}, nil)
}
func (h *Auth) Me(c *gin.Context) {
	s, ok := authdomain.CurrentSession(c)
	if !ok {
		response.Error(c, apperror.Unauthorized())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"user": publicUser(s.User), "expires_at": s.ExpiresAt}, nil)
}
func (h *Auth) Logout(c *gin.Context) {
	s, _ := authdomain.CurrentSession(c)
	_ = h.service.Logout(c.Request.Context(), s.ID)
	h.clearCookie(c)
	response.NoContent(c)
}
func (h *Auth) LogoutAll(c *gin.Context) {
	s, _ := authdomain.CurrentSession(c)
	_ = h.service.LogoutAll(c.Request.Context(), s.UserID)
	h.clearCookie(c)
	response.NoContent(c)
}
func (h *Auth) Forgot(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email,max=320"`
	}
	if e := validation.BindJSON(c, &req); e != nil {
		response.Error(c, e)
		return
	}
	token, err := h.service.CreateReset(c.Request.Context(), req.Email)
	if err == nil && token != "" && h.notifier != nil {
		_ = h.notifier.SendPasswordReset(c.Request.Context(), strings.ToLower(strings.TrimSpace(req.Email)), token)
	}
	response.JSON(c, http.StatusAccepted, gin.H{"message": "If the account exists, password reset instructions will be sent."}, nil)
}
func (h *Auth) Reset(c *gin.Context) {
	var req resetRequest
	if e := validation.BindJSON(c, &req); e != nil {
		response.Error(c, e)
		return
	}
	if err := h.service.ResetPassword(c.Request.Context(), req.Token, req.Password); err != nil {
		response.Error(c, apperror.Validation(map[string][]string{"token": {"The reset link is invalid or expired."}}))
		return
	}
	h.clearCookie(c)
	response.NoContent(c)
}
func (h *Auth) Change(c *gin.Context) {
	var req changeRequest
	if e := validation.BindJSON(c, &req); e != nil {
		response.Error(c, e)
		return
	}
	s, _ := authdomain.CurrentSession(c)
	if err := h.service.ChangePassword(c.Request.Context(), s, req.CurrentPassword, req.NewPassword); err != nil {
		response.Error(c, apperror.Validation(map[string][]string{"current_password": {"The current password is incorrect."}}))
		return
	}
	response.NoContent(c)
}
func (h *Auth) setCookie(c *gin.Context, token string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(h.cfg.Session.CookieName, token, maxAge, "/", "", h.cfg.App.Environment == "production", true)
}
func (h *Auth) setCSRFCookie(c *gin.Context, token string, maxAge int) {
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie("kadi_csrf", token, maxAge, "/", "", h.cfg.App.Environment == "production", false)
}
func (h *Auth) clearCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(h.cfg.Session.CookieName, "", -1, "/", "", h.cfg.App.Environment == "production", true)
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie("kadi_csrf", "", -1, "/", "", h.cfg.App.Environment == "production", false)
}
func publicUser(u authdomain.User) gin.H {
	return gin.H{"id": u.ID, "full_name": u.FullName, "email": u.Email, "status": u.Status, "roles": u.Roles, "permissions": u.Permissions, "last_login_at": u.LastLoginAt}
}
