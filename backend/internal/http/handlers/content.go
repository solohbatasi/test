package handlers

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/kadilabs/kadi-labs/backend/internal/apperror"
	authdomain "github.com/kadilabs/kadi-labs/backend/internal/auth"
	"github.com/kadilabs/kadi-labs/backend/internal/content"
	"github.com/kadilabs/kadi-labs/backend/internal/http/response"
	"github.com/kadilabs/kadi-labs/backend/internal/http/validation"
)

type Content struct{ service *content.Service }

func NewContent(s *content.Service) *Content { return &Content{service: s} }
func domain(c *gin.Context) content.Domain {
	path := c.FullPath()
	switch {
	case strings.Contains(path, "/products"):
		return content.Product
	case strings.Contains(path, "/services"):
		return content.ServiceDomain
	case strings.Contains(path, "/industries"):
		return content.Industry
	case strings.Contains(path, "/case-studies"):
		return content.CaseStudy
	}
	return ""
}
func options(c *gin.Context) content.ListOptions {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	return content.ListOptions{Page: page, PageSize: size, Search: c.Query("search"), Status: c.Query("status")}
}
func (h *Content) PublicList(c *gin.Context) {
	d := domain(c)
	items, total, e := h.service.PublicList(c, d, options(c))
	if e != nil {
		handleContentError(c, e)
		return
	}
	o := options(c)
	response.JSON(c, http.StatusOK, items, validation.PageMeta(o.Page, o.PageSize, total))
}
func (h *Content) PublicGet(c *gin.Context) {
	item, e := h.service.PublicBySlug(c, domain(c), c.Param("slug"))
	if e != nil {
		handleContentError(c, e)
		return
	}
	response.JSON(c, http.StatusOK, item, nil)
}
func (h *Content) AdminList(c *gin.Context) {
	items, total, e := h.service.AdminList(c, domain(c), options(c))
	if e != nil {
		handleContentError(c, e)
		return
	}
	o := options(c)
	response.JSON(c, http.StatusOK, items, validation.PageMeta(o.Page, o.PageSize, total))
}
func (h *Content) AdminGet(c *gin.Context) {
	item, e := h.service.AdminByID(c, domain(c), c.Param("id"))
	if e != nil {
		handleContentError(c, e)
		return
	}
	response.JSON(c, http.StatusOK, item, nil)
}
func (h *Content) Create(c *gin.Context) {
	var in content.Input
	if e := validation.BindJSON(c, &in); e != nil {
		response.Error(c, e)
		return
	}
	normalize(&in)
	if fields := validateInput(domain(c), in); len(fields) > 0 {
		response.Error(c, apperror.Validation(fields))
		return
	}
	s, _ := authdomain.CurrentSession(c)
	item, e := h.service.Create(c, domain(c), in, s.UserID)
	if e != nil {
		handleContentError(c, e)
		return
	}
	response.JSON(c, http.StatusCreated, item, nil)
}
func (h *Content) Update(c *gin.Context) {
	var in content.Input
	if e := validation.BindJSON(c, &in); e != nil {
		response.Error(c, e)
		return
	}
	normalize(&in)
	if fields := validateInput(domain(c), in); len(fields) > 0 {
		response.Error(c, apperror.Validation(fields))
		return
	}
	s, _ := authdomain.CurrentSession(c)
	item, e := h.service.Update(c, domain(c), c.Param("id"), in, s.UserID)
	if e != nil {
		handleContentError(c, e)
		return
	}
	response.JSON(c, http.StatusOK, item, nil)
}
func (h *Content) State(c *gin.Context) {
	var in struct {
		Status      string     `json:"status" binding:"required,oneof=draft scheduled published archived"`
		PublishedAt *time.Time `json:"published_at"`
	}
	if e := validation.BindJSON(c, &in); e != nil {
		response.Error(c, e)
		return
	}
	if in.Status == "scheduled" && (in.PublishedAt == nil || !in.PublishedAt.After(time.Now())) {
		response.Error(c, apperror.Validation(map[string][]string{"published_at": {"A future publication time is required."}}))
		return
	}
	c.Set("audit_action", strings.ReplaceAll(string(domain(c)), "_", "")+"."+in.Status)
	s, _ := authdomain.CurrentSession(c)
	if e := h.service.SetState(c, domain(c), c.Param("id"), in.Status, in.PublishedAt, s.UserID); e != nil {
		handleContentError(c, e)
		return
	}
	response.NoContent(c)
}
func (h *Content) Delete(c *gin.Context) {
	if e := h.service.Delete(c, domain(c), c.Param("id")); e != nil {
		handleContentError(c, e)
		return
	}
	response.NoContent(c)
}
func (h *Content) Order(c *gin.Context) {
	var in struct {
		SortOrder int `json:"sort_order" binding:"min=0,max=1000000"`
	}
	if e := validation.BindJSON(c, &in); e != nil {
		response.Error(c, e)
		return
	}
	if e := h.service.Order(c, domain(c), c.Param("id"), in.SortOrder); e != nil {
		handleContentError(c, e)
		return
	}
	response.NoContent(c)
}
func (h *Content) SEO(c *gin.Context) {
	var in content.SEOInput
	if e := validation.BindJSON(c, &in); e != nil {
		response.Error(c, e)
		return
	}
	if e := h.service.UpsertSEO(c, domain(c), c.Param("id"), in); e != nil {
		handleContentError(c, e)
		return
	}
	response.NoContent(c)
}
func (h *Content) AttachMedia(c *gin.Context) {
	var in struct {
		MediaID   string `json:"media_id" binding:"required,uuid"`
		Role      string `json:"role" binding:"required,oneof=cover gallery screenshot architecture"`
		SortOrder int    `json:"sort_order" binding:"min=0"`
	}
	if e := validation.BindJSON(c, &in); e != nil {
		response.Error(c, e)
		return
	}
	if e := h.service.AttachMedia(c, domain(c), c.Param("id"), in.MediaID, in.Role, in.SortOrder); e != nil {
		handleContentError(c, e)
		return
	}
	response.NoContent(c)
}
func (h *Content) Feature(c *gin.Context) {
	var in struct {
		ID          string `json:"id"`
		Title       string `json:"title" binding:"required,min=2,max=160"`
		Description string `json:"description" binding:"required,min=5"`
		Icon        string `json:"icon" binding:"max=80"`
		SortOrder   int    `json:"sort_order" binding:"min=0"`
	}
	if e := validation.BindJSON(c, &in); e != nil {
		response.Error(c, e)
		return
	}
	id, e := h.service.UpsertFeature(c, c.Param("id"), in.ID, in.Title, in.Description, in.Icon, in.SortOrder)
	if e != nil {
		handleContentError(c, e)
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"id": id}, nil)
}
func normalize(in *content.Input) {
	in.Name = validation.Trim(in.Name)
	in.Title = validation.Trim(in.Title)
	in.Slug = content.Slug(in.Slug)
	in.Summary = validation.Trim(in.Summary)
	if in.Status == "" {
		in.Status = "draft"
	}
}
func validateInput(d content.Domain, in content.Input) map[string][]string {
	f := map[string][]string{}
	if (d == content.CaseStudy && len(in.Title) < 2) || (d != content.CaseStudy && len(in.Name) < 2) {
		f["name"] = []string{"A name or title is required."}
	}
	if len(in.Slug) < 2 {
		f["slug"] = []string{"A valid slug is required."}
	}
	if len(in.Summary) < 10 {
		f["summary"] = []string{"A summary of at least 10 characters is required."}
	}
	if !validation.ValidEnum(in.Status, "draft", "scheduled", "published", "archived") {
		f["status"] = []string{"The status is invalid."}
	}
	if (in.Status == "published" || in.Status == "scheduled") && in.PublishedAt == nil {
		f["published_at"] = []string{"A publication time is required."}
	}
	if in.ExternalURL != nil {
		u, e := url.ParseRequestURI(*in.ExternalURL)
		if e != nil || u.Scheme != "https" || u.Host == "" {
			f["external_url"] = []string{"A valid HTTPS URL is required."}
		}
	}
	return f
}
func handleContentError(c *gin.Context, e error) {
	var pg *pgconn.PgError
	if errors.Is(e, content.ErrNotFound) {
		response.Error(c, apperror.NotFound())
	} else if errors.As(e, &pg) && pg.Code == "23505" {
		response.Error(c, apperror.Conflict("The slug is already in use."))
	} else if errors.As(e, &pg) && pg.Code == "23503" {
		response.Error(c, apperror.Validation(map[string][]string{"relations": {"A related record is invalid."}}))
	} else {
		_ = c.Error(e)
	}
}
func (h *Content) MediaList(c *gin.Context) {
	items, e := h.service.ListMedia(c, 100, 0)
	if e != nil {
		handleContentError(c, e)
		return
	}
	response.JSON(c, http.StatusOK, items, nil)
}
func (h *Content) MediaCreate(c *gin.Context) {
	var in struct {
		StorageKey       string `json:"storage_key" binding:"required,max=500"`
		OriginalFilename string `json:"original_filename" binding:"required,max=255"`
		MIMEType         string `json:"mime_type" binding:"required,oneof=image/png image/jpeg image/webp image/avif"`
		ByteSize         int64  `json:"byte_size" binding:"min=0,max=10485760"`
		AltText          string `json:"alt_text" binding:"required,max=500"`
		Caption          string `json:"caption" binding:"max=1000"`
	}
	if e := validation.BindJSON(c, &in); e != nil {
		response.Error(c, e)
		return
	}
	s, _ := authdomain.CurrentSession(c)
	item, e := h.service.CreateMedia(c, in.StorageKey, in.OriginalFilename, in.MIMEType, in.ByteSize, in.AltText, in.Caption, s.UserID)
	if e != nil {
		handleContentError(c, e)
		return
	}
	response.JSON(c, http.StatusCreated, item, nil)
}
func (h *Content) TechnologyList(c *gin.Context) {
	items, e := h.service.ListTechnologies(c)
	if e != nil {
		handleContentError(c, e)
		return
	}
	response.JSON(c, http.StatusOK, items, nil)
}
func (h *Content) TechnologyCreate(c *gin.Context) {
	var in struct {
		Name        string `json:"name" binding:"required,min=2,max=120"`
		Slug        string `json:"slug" binding:"required"`
		Description string `json:"description" binding:"max=1000"`
		SortOrder   int    `json:"sort_order" binding:"min=0"`
	}
	if e := validation.BindJSON(c, &in); e != nil {
		response.Error(c, e)
		return
	}
	item, e := h.service.CreateTechnology(c, in.Name, in.Slug, in.Description, in.SortOrder)
	if e != nil {
		handleContentError(c, e)
		return
	}
	response.JSON(c, http.StatusCreated, item, nil)
}
