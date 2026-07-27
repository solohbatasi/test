package handlers

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	authdomain "github.com/kadilabs/kadi-labs/backend/internal/auth"
	"github.com/kadilabs/kadi-labs/backend/internal/careers"
	"github.com/kadilabs/kadi-labs/backend/internal/http/response"
	"github.com/kadilabs/kadi-labs/backend/internal/inquiries"
	"github.com/kadilabs/kadi-labs/backend/internal/media"
	"github.com/kadilabs/kadi-labs/backend/internal/settings"
)

type operationAuditor interface {
	Audit(context.Context, authdomain.Audit) error
}
type Operations struct {
	inquiries *inquiries.Service
	careers   *careers.Service
	settings  *settings.Service
	media     *media.Service
	audit     operationAuditor
}

func NewOperations(i *inquiries.Service, c *careers.Service, s *settings.Service, m *media.Service, a operationAuditor) *Operations {
	return &Operations{i, c, s, m, a}
}
func (o *Operations) CreateInquiry(c *gin.Context) {
	var in inquiries.Input
	if c.ShouldBindJSON(&in) != nil {
		validationError(c)
		return
	}
	id, err := o.inquiries.Create(c, in, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		if err == inquiries.ErrDuplicate {
			c.JSON(202, gin.H{"data": gin.H{"accepted": true}, "request_id": c.GetString("request_id")})
			return
		}
		validationError(c)
		return
	}
	c.JSON(201, gin.H{"data": gin.H{"id": id, "accepted": true}, "request_id": c.GetString("request_id")})
}
func (o *Operations) InquiryList(c *gin.Context) {
	limit := 50
	if v, _ := strconv.Atoi(c.DefaultQuery("page_size", "50")); v > 0 && v <= 100 {
		limit = v
	}
	r, e := o.inquiries.List(c, c.Query("status"), strings.TrimSpace(c.Query("search")), limit, 0)
	if e != nil {
		operationError(c)
		return
	}
	response.JSON(c, http.StatusOK, r, nil)
}
func (o *Operations) InquiryGet(c *gin.Context) {
	r, e := o.inquiries.Get(c, c.Param("id"))
	if e != nil {
		operationError(c)
		return
	}
	o.record(c, "inquiry.view", "inquiry", c.Param("id"))
	response.JSON(c, http.StatusOK, r, nil)
}
func (o *Operations) InquiryUpdate(c *gin.Context) {
	var in struct {
		Status        string `json:"status"`
		AssignedTo    string `json:"assigned_to"`
		InternalNotes string `json:"internal_notes"`
		Archive       bool   `json:"archive"`
	}
	if c.ShouldBindJSON(&in) != nil {
		validationError(c)
		return
	}
	if e := o.inquiries.Update(c, c.Param("id"), in.Status, in.AssignedTo, in.InternalNotes, in.Archive); e != nil {
		operationError(c)
		return
	}
	o.record(c, "inquiry.update", "inquiry", c.Param("id"))
	c.Status(204)
}
func (o *Operations) InquiryExport(c *gin.Context) {
	r, e := o.inquiries.Export(c)
	if e != nil {
		operationError(c)
		return
	}
	c.Header("Content-Disposition", "attachment; filename=inquiries.csv")
	c.Header("Content-Type", "text/csv; charset=utf-8")
	w := csv.NewWriter(c.Writer)
	w.WriteAll(r)
}
func (o *Operations) Careers(c *gin.Context) {
	r, e := o.careers.PublicList(c)
	if e != nil {
		operationError(c)
		return
	}
	response.JSON(c, http.StatusOK, r, nil)
}
func (o *Operations) Career(c *gin.Context) {
	r, e := o.careers.PublicGet(c, c.Param("slug"))
	if e != nil {
		c.Status(404)
		return
	}
	response.JSON(c, http.StatusOK, r, nil)
}
func (o *Operations) Apply(c *gin.Context) {
	if e := c.Request.ParseMultipartForm(careers.MaxCVBytes + (1 << 20)); e != nil {
		c.Status(413)
		return
	}
	consent, _ := strconv.ParseBool(c.PostForm("consent"))
	file, e := c.FormFile("cv")
	if e != nil {
		validationError(c)
		return
	}
	a := careers.Application{FullName: c.PostForm("full_name"), Email: c.PostForm("email"), Phone: c.PostForm("phone"), Location: c.PostForm("location"), PortfolioURL: c.PostForm("portfolio_url"), GitHubURL: c.PostForm("github_url"), LinkedInURL: c.PostForm("linkedin_url"), CoverMessage: c.PostForm("cover_message"), Consent: consent}
	id, e := o.careers.Apply(c, c.Param("id"), a, file, c.ClientIP())
	if e != nil {
		validationError(c)
		return
	}
	c.JSON(201, gin.H{"data": gin.H{"id": id}, "request_id": c.GetString("request_id")})
}
func (o *Operations) Applications(c *gin.Context) {
	r, e := o.careers.ListApplications(c, c.Query("status"))
	if e != nil {
		operationError(c)
		return
	}
	response.JSON(c, http.StatusOK, r, nil)
}
func (o *Operations) ApplicationUpdate(c *gin.Context) {
	var in struct {
		Status  string `json:"status"`
		Archive bool   `json:"archive"`
	}
	if c.ShouldBindJSON(&in) != nil {
		validationError(c)
		return
	}
	if e := o.careers.UpdateApplication(c, c.Param("id"), in.Status, in.Archive); e != nil {
		validationError(c)
		return
	}
	c.Status(204)
}
func (o *Operations) CareerAdminList(c *gin.Context) {
	r, e := o.careers.AdminList(c)
	if e != nil {
		operationError(c)
		return
	}
	response.JSON(c, http.StatusOK, r, nil)
}
func (o *Operations) CareerSave(c *gin.Context) {
	var in careers.CareerInput
	if c.ShouldBindJSON(&in) != nil {
		validationError(c)
		return
	}
	session, _ := authdomain.CurrentSession(c)
	id, e := o.careers.Save(c, c.Param("id"), in, session.UserID)
	if e != nil {
		validationError(c)
		return
	}
	c.JSON(200, gin.H{"data": gin.H{"id": id}, "request_id": c.GetString("request_id")})
}
func (o *Operations) CV(c *gin.Context) {
	r, mime, name, e := o.careers.OpenCV(c, c.Param("id"))
	if e != nil {
		c.Status(404)
		return
	}
	defer r.Close()
	o.record(c, "application.cv_access", "application", c.Param("id"))
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, strings.ReplaceAll(name, `"`, `_`)))
	c.DataFromReader(200, -1, mime, r, nil)
}
func (o *Operations) PublicSettings(c *gin.Context) {
	r, e := o.settings.Public(c)
	if e != nil {
		operationError(c)
		return
	}
	response.JSON(c, http.StatusOK, r, nil)
}
func (o *Operations) Settings(c *gin.Context) {
	r, e := o.settings.All(c)
	if e != nil {
		operationError(c)
		return
	}
	response.JSON(c, http.StatusOK, r, nil)
}
func (o *Operations) Setting(c *gin.Context) {
	var in struct {
		Value json.RawMessage `json:"value"`
	}
	if c.ShouldBindJSON(&in) != nil {
		validationError(c)
		return
	}
	session, _ := authdomain.CurrentSession(c)
	if e := o.settings.Set(c, c.Param("key"), in.Value, session.UserID); e != nil {
		validationError(c)
		return
	}
	o.record(c, "settings.update", "setting", "")
	c.Status(204)
}
func (o *Operations) MediaUpload(c *gin.Context) {
	if e := c.Request.ParseMultipartForm(media.MaxBytes + (1 << 20)); e != nil {
		c.Status(413)
		return
	}
	file, e := c.FormFile("file")
	if e != nil {
		validationError(c)
		return
	}
	session, _ := authdomain.CurrentSession(c)
	id, e := o.media.Upload(c, file, c.PostForm("alt_text"), c.PostForm("caption"), c.PostForm("attribution"), c.DefaultPostForm("visibility", "public"), session.UserID)
	if e != nil {
		validationError(c)
		return
	}
	c.JSON(201, gin.H{"data": gin.H{"id": id}, "request_id": c.GetString("request_id")})
}
func (o *Operations) PublicMedia(c *gin.Context) {
	r, mime, e := o.media.OpenPublic(c, c.Param("id"))
	if e != nil {
		c.Status(404)
		return
	}
	defer r.Close()
	c.Header("Cache-Control", "public, max-age=86400, immutable")
	c.DataFromReader(200, -1, mime, r, nil)
}
func (o *Operations) MediaDelete(c *gin.Context) {
	detach := c.Query("detach") == "true"
	if e := o.media.Delete(c, c.Param("id"), detach); e != nil {
		c.JSON(409, gin.H{"error": gin.H{"code": "conflict", "message": e.Error()}, "request_id": c.GetString("request_id")})
		return
	}
	o.record(c, "media.delete", "media", c.Param("id"))
	c.Status(204)
}
func (o *Operations) record(c *gin.Context, action, target, id string) {
	if o.audit == nil {
		return
	}
	session, _ := authdomain.CurrentSession(c)
	_ = o.audit.Audit(c, authdomain.Audit{ActorID: session.UserID, Action: action, TargetType: target, TargetID: id, RequestID: c.GetString("request_id"), IP: c.ClientIP(), UserAgent: c.Request.UserAgent(), Outcome: "success"})
}
func validationError(c *gin.Context) {
	c.JSON(422, gin.H{"error": gin.H{"code": "validation_error", "message": "Please review the submitted information."}, "request_id": c.GetString("request_id")})
}
func operationError(c *gin.Context) {
	c.JSON(http.StatusInternalServerError, gin.H{"error": gin.H{"code": "internal_error", "message": "The request could not be completed."}, "request_id": c.GetString("request_id")})
}
