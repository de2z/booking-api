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
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Options struct {
	TrustedProxies []string
	Health         *handler.HealthHandler
	Product        *handler.ProductHandler
	Reservation    *handler.ReservationHandler
	Logger         *slog.Logger
	Swagger        bool
}

func New(opts Options) (*gin.Engine, error) {
	route := gin.New()

	if opts.Health == nil {
		return nil, fmt.Errorf("router: health handler is required")
	}

	if opts.Product == nil {
		return nil, fmt.Errorf("router: product handler is required")
	}

	if opts.Reservation == nil {
		return nil, fmt.Errorf("router: reservation handler is required")
	}

	route.Use(middleware.RequestID(), middleware.Logger(opts.Logger, "/healthz", "/readyz"), gin.CustomRecovery(func(c *gin.Context, err any) {
		respond.Error(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
	}))

	if opts.Swagger {
		route.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	// Without this, a known path with the wrong method (e.g. PUT /healthz)
	// falls through to NoRoute and returns 404 instead of 405.
	route.HandleMethodNotAllowed = true

	route.NoMethod(func(c *gin.Context) {
		respond.Error(c, http.StatusMethodNotAllowed, response.CodeMethodNotAllowed, "method not allowed")
	})

	route.NoRoute(func(c *gin.Context) {
		respond.Error(c, http.StatusNotFound, response.CodeNotFound, "route not found")
	})

	route.GET("/healthz", opts.Health.LivenessCheck)

	route.GET("/readyz", opts.Health.ReadinessCheck)

	// products
	pRoute := route.Group("/products")
	pRoute.GET("", opts.Product.List)
	pRoute.POST("", opts.Product.Create)
	pRoute.GET("/:id", opts.Product.GetByID)

	// reservation
	resvRoute := route.Group("/reservations")
	resvRoute.POST("", opts.Reservation.Create)
	resvRoute.POST("/:id/pickup", opts.Reservation.Pickup)
	resvRoute.POST("/:id/cancel", opts.Reservation.Cancel)

	err := route.SetTrustedProxies(opts.TrustedProxies)

	if err != nil {
		return nil, fmt.Errorf("set trusted proxies: %w", err)
	}

	return route, nil
}
