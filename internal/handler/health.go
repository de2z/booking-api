package handler

import (
	"context"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/de2z/booking-api/core/response"
	"github.com/de2z/booking-api/internal/respond"
	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	shuttingDown atomic.Bool
	db           Pinger
}

type Pinger interface {
	Ping(ctx context.Context) error
}

func NewHealthHandler(db Pinger) *HealthHandler {
	return &HealthHandler{
		db: db,
	}
}

func (h *HealthHandler) LivenessCheck(c *gin.Context) {
	respond.OK(c, http.StatusOK, gin.H{"status": "healthy"})
}

func (h *HealthHandler) ReadinessCheck(c *gin.Context) {
	if h.shuttingDown.Load() {
		respond.Error(c, http.StatusServiceUnavailable, response.CodeUnavailable, "service is shutting down")
		return
	}

	if h.db != nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		err := h.db.Ping(ctx)

		if err != nil {
			respond.Error(c, http.StatusServiceUnavailable, response.CodeUnavailable, "database unavailable")
			return
		}
	}

	respond.OK(c, http.StatusOK, gin.H{"status": "ready"})
}

func (h *HealthHandler) MarkShuttingDown() {
	h.shuttingDown.Store(true)
}
