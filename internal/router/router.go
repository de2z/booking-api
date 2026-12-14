package router

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/de2z/booking-api/core/response"
	"github.com/de2z/booking-api/internal/handler"
	"github.com/de2z/booking-api/internal/middleware"
	"github.com/de2z/booking-api/internal/respond"
	"github.com/gin-gonic/gin"
)

type Options struct {
	TrustedProxies []string
	Health         *handler.HealthHandler
	Logger         *slog.Logger
}

func New(opts Options) (*gin.Engine, error) {
	route := gin.New()

	if opts.Health == nil {
		return nil, fmt.Errorf("router: health handler is required")
	}

	route.Use(middleware.RequestID(), middleware.Logger(opts.Logger, "/healthz", "/readyz"), gin.CustomRecovery(func(c *gin.Context, err any) {
		respond.Error(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
	}))

	route.NoRoute(func(c *gin.Context) {
		respond.Error(c, http.StatusNotFound, response.CodeNotFound, "route not found")
	})

	route.GET("/healthz", opts.Health.LivenessCheck)

	route.GET("/readyz", opts.Health.ReadinessCheck)

	err := route.SetTrustedProxies(opts.TrustedProxies)

	if err != nil {
		return nil, fmt.Errorf("set trusted proxies: %w", err)
	}

	return route, nil
}
