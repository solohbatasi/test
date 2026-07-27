package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kadilabs/kadi-labs/backend/internal/apperror"
	"github.com/kadilabs/kadi-labs/backend/internal/database"
	"github.com/kadilabs/kadi-labs/backend/internal/http/response"
)

type System struct {
	db      database.Pool
	timeout time.Duration
}

func NewSystem(db database.Pool, timeout time.Duration) *System {
	return &System{db: db, timeout: timeout}
}

func (h *System) Health(c *gin.Context) {
	response.JSON(c, http.StatusOK, gin.H{"status": "ok"}, nil)
}

func (h *System) Readiness(c *gin.Context) {
	if h.db == nil {
		response.Error(c, apperror.ServiceUnavailable())
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.timeout)
	defer cancel()
	if err := h.db.Ping(ctx); err != nil {
		response.Error(c, apperror.ServiceUnavailable())
		return
	}
	response.JSON(c, http.StatusOK, gin.H{"status": "ready"}, nil)
}
