package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/kadilabs/kadi-labs/backend/internal/apperror"
	authdomain "github.com/kadilabs/kadi-labs/backend/internal/auth"
	"github.com/kadilabs/kadi-labs/backend/internal/http/response"
	"github.com/kadilabs/kadi-labs/backend/internal/http/validation"
	"github.com/kadilabs/kadi-labs/backend/internal/users"
	"net/http"
)

type Users struct{ service *users.Service }

func NewUsers(s *users.Service) *Users { return &Users{service: s} }
func (h *Users) List(c *gin.Context) {
	var q validation.Pagination
	if e := validation.BindQuery(c, &q); e != nil {
		response.Error(c, e)
		return
	}
	q.Defaults()
	items, e := h.service.List(c, q.PageSize, (q.Page-1)*q.PageSize)
	if e != nil {
		_ = c.Error(e)
		return
	}
	response.JSON(c, http.StatusOK, items, map[string]any{"page": q.Page, "page_size": q.PageSize})
}
func (h *Users) Create(c *gin.Context) {
	var r struct {
		FullName string   `json:"full_name" binding:"required,min=2,max=160"`
		Email    string   `json:"email" binding:"required,email,max=320"`
		Password string   `json:"password" binding:"required,min=12,max=1024"`
		Roles    []string `json:"roles" binding:"required,min=1,dive,oneof=super_administrator content_manager editor"`
	}
	if e := validation.BindJSON(c, &r); e != nil {
		response.Error(c, e)
		return
	}
	s, _ := authdomain.CurrentSession(c)
	u, e := h.service.Create(c, r.FullName, r.Email, r.Password, r.Roles, s.UserID)
	if e != nil {
		response.Error(c, apperror.Conflict("The user could not be created."))
		return
	}
	response.JSON(c, http.StatusCreated, u, nil)
}
func (h *Users) Status(c *gin.Context) {
	var r struct {
		Status string `json:"status" binding:"required,oneof=active suspended disabled"`
	}
	if e := validation.BindJSON(c, &r); e != nil {
		response.Error(c, e)
		return
	}
	s, _ := authdomain.CurrentSession(c)
	e := h.service.SetStatus(c, c.Param("id"), r.Status, s.UserID)
	if e == authdomain.ErrLastSuperAdmin {
		response.Error(c, apperror.Conflict("The final active Super Administrator cannot be suspended or disabled."))
		return
	}
	if e != nil {
		_ = c.Error(e)
		return
	}
	response.NoContent(c)
}
func (h *Users) Update(c *gin.Context) {
	var r struct {
		FullName string `json:"full_name" binding:"required,min=2,max=160"`
		Email    string `json:"email" binding:"required,email,max=320"`
	}
	if e := validation.BindJSON(c, &r); e != nil {
		response.Error(c, e)
		return
	}
	if e := h.service.Update(c, c.Param("id"), r.FullName, r.Email); e != nil {
		response.Error(c, apperror.Conflict("The user could not be updated."))
		return
	}
	response.NoContent(c)
}
func (h *Users) AssignRole(c *gin.Context) {
	var r struct {
		Role string `json:"role" binding:"required,oneof=super_administrator content_manager editor"`
	}
	if e := validation.BindJSON(c, &r); e != nil {
		response.Error(c, e)
		return
	}
	s, _ := authdomain.CurrentSession(c)
	if e := h.service.AssignRole(c, c.Param("id"), r.Role, s.UserID); e != nil {
		response.Error(c, apperror.Validation(map[string][]string{"role": {"The role is invalid."}}))
		return
	}
	response.NoContent(c)
}
func (h *Users) RemoveRole(c *gin.Context) {
	e := h.service.RemoveRole(c, c.Param("id"), c.Param("role"))
	if e == authdomain.ErrLastSuperAdmin {
		response.Error(c, apperror.Conflict("The final active Super Administrator cannot lose access."))
		return
	}
	if e != nil {
		_ = c.Error(e)
		return
	}
	response.NoContent(c)
}
func (h *Users) Revoke(c *gin.Context) {
	if e := h.service.RevokeSessions(c, c.Param("id")); e != nil {
		_ = c.Error(e)
		return
	}
	response.NoContent(c)
}
