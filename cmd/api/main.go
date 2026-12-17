package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/de2z/booking-api/docs"

	"github.com/de2z/booking-api/core/config"
	"github.com/de2z/booking-api/core/database"
	"github.com/de2z/booking-api/core/httpserver"
	"github.com/de2z/booking-api/core/logger"
	"github.com/de2z/booking-api/internal/handler"
	"github.com/de2z/booking-api/internal/product"
	"github.com/de2z/booking-api/internal/reservation"
	"github.com/de2z/booking-api/internal/router"
	"github.com/de2z/booking-api/internal/worker"
	"github.com/gin-gonic/gin"
)

const (
	reservationTTL = 24 * time.Hour
	expiryInterval = time.Minute
	expiryBatch    = 100
)

// @title			booking-api
// @version		1.0
// @BasePath		/
// @description	reservation API that prevents overselling under concurrent requests
func main() {

	if err := run(); err != nil {
		slog.Error("application failed", "error", err)
		os.Exit(1)
	}

}

func run() error {
	cfg, err := config.Load()

	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if cfg.App.Env != "development" {
		gin.SetMode(gin.ReleaseMode)
	}

	log := logger.New(os.Stdout, logger.Options{
		Level:   cfg.Log.Level,
		Format:  cfg.Log.Format,
		AppName: cfg.App.Name,
		Env:     cfg.App.Env,
	})

	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	defer stop()

	pool, err := database.Connect(ctx, database.Options{
		Host:           cfg.DB.Host,
		Port:           cfg.DB.Port,
		Name:           cfg.DB.Name,
		User:           cfg.DB.Username,
		Password:       cfg.DB.Password,
		SSLMode:        cfg.DB.SSLMode,
		MaxConns:       cfg.DB.MaxConns,
		ConnectTimeout: cfg.DB.ConnectTimeout,
	})

	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	defer pool.Close()

	log.Info("database connected", "host", cfg.DB.Host, "name", cfg.DB.Name)

	// health
	handlerHealth := handler.NewHealthHandler(pool)
	// product
	repoProduct := product.NewRepository(pool)
	svcProduct := product.NewService(repoProduct)
	handlerProduct := handler.NewProductHandler(svcProduct)
	// reservation
	repoReservation := reservation.NewRepository(pool)
	svcReservation := reservation.NewService(repoReservation, reservationTTL)
	handlerReservation := handler.NewReservationHandler(svcReservation)

	// worker
	expiry, err := worker.NewExpiry(repoReservation, expiryInterval, expiryBatch, log)
	if err != nil {
		return fmt.Errorf("build expiry worker: %w", err)
	}

	r, err := router.New(router.Options{
		TrustedProxies: cfg.HTTP.TrustedProxies,
		Health:         handlerHealth,
		Product:        handlerProduct,
		Reservation:    handlerReservation,
		Logger:         log,
		Swagger:        cfg.App.Env == "development",
	})

	if err != nil {
		return fmt.Errorf("build router: %w", err)
	}

	srv := httpserver.New(httpserver.Options{
		Addr:              net.JoinHostPort("", cfg.HTTP.Port),
		Handler:           r,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
		MaxHeaderBytes:    cfg.HTTP.MaxHeaderBytes,
		ShutdownTimeout:   cfg.Shutdown.Period,
		HardPeriod:        cfg.Shutdown.HardPeriod,
		DrainDelay:        cfg.Shutdown.DrainDelay,
		Logger:            log,
		OnShutdown:        handlerHealth.MarkShuttingDown,
	})

	workerCtx, cancel := context.WithCancel(ctx)
	workerDone := make(chan struct{})

	go func() {
		expiry.Run(workerCtx)
		close(workerDone)
	}()

	err = srv.Run(ctx)

	cancel()

	<-workerDone

	return err

}
