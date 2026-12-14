package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

type Options struct {
	Addr              string
	Handler           http.Handler
	ReadTimeout       time.Duration
	ReadHeaderTimeout time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	MaxHeaderBytes    int

	ShutdownTimeout time.Duration
	HardPeriod      time.Duration
	DrainDelay      time.Duration

	OnShutdown func()
	Logger     *slog.Logger
}

type Server struct {
	opts   Options
	logger *slog.Logger
}

func New(opts Options) *Server {
	l := opts.Logger
	if l == nil {
		l = slog.Default()
	}

	if opts.ShutdownTimeout == 0 {
		opts.ShutdownTimeout = 15 * time.Second
	}

	return &Server{opts: opts, logger: l}
}

func (s *Server) Run(ctx context.Context) error {

	ongoingCtx, stopOngoingGracefully := context.WithCancel(context.Background())

	defer stopOngoingGracefully()

	server := http.Server{
		Addr:              s.opts.Addr,
		Handler:           s.opts.Handler,
		ReadTimeout:       s.opts.ReadTimeout,
		WriteTimeout:      s.opts.WriteTimeout,
		ReadHeaderTimeout: s.opts.ReadHeaderTimeout,
		MaxHeaderBytes:    s.opts.MaxHeaderBytes,
		IdleTimeout:       s.opts.IdleTimeout,
		BaseContext: func(_ net.Listener) context.Context {
			return ongoingCtx
		},
	}

	servErr := make(chan error, 1)

	go func() {
		s.logger.Info("server starting", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			servErr <- err
		}
	}()

	select {
	case err := <-servErr:
		return fmt.Errorf("start server: %w", err)
	case <-ctx.Done():
	}

	s.logger.Info("received shutdown signal, shutting down")

	if s.opts.OnShutdown != nil {
		s.opts.OnShutdown()
	}

	time.Sleep(s.opts.DrainDelay)
	s.logger.Info("readiness check propagated, now waiting for ongoing request finish")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.opts.ShutdownTimeout)

	defer cancel()

	err := server.Shutdown(shutdownCtx)
	stopOngoingGracefully()
	if err != nil {
		time.Sleep(s.opts.HardPeriod)
		return fmt.Errorf("forced shutdown: %w", err)
	}

	s.logger.Info("server stopped")

	return nil
}
