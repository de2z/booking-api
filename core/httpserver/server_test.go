package httpserver

import (
	"context"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

func TestRun_GracefulShutdownReturnsNil(t *testing.T) {

	srv := New(Options{
		Addr:            "127.0.0.1:0",
		Handler:         http.NotFoundHandler(),
		ShutdownTimeout: time.Second,
		HardPeriod:      0,
		DrainDelay:      0,
	})

	ctx, cancel := context.WithCancel(context.Background())

	errCh := make(chan error, 1)

	go func() { errCh <- srv.Run(ctx) }()

	time.Sleep(100 * time.Millisecond)

	cancel()

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Run() error = %v, want nil", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("Run() did not return after context cancel")
	}
}

func TestRun_CallOnShutdown(t *testing.T) {
	var called atomic.Bool
	srv := New(Options{
		Addr:            "127.0.0.1:0",
		Handler:         http.NotFoundHandler(),
		ShutdownTimeout: time.Second,
		HardPeriod:      0,
		DrainDelay:      0,
		OnShutdown:      func() { called.Store(true) },
	})

	ctx, cancel := context.WithCancel(context.Background())

	errCh := make(chan error, 1)

	go func() { errCh <- srv.Run(ctx) }()

	time.Sleep(100 * time.Millisecond)

	cancel()

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Run() error = %v, want nill", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("Run() did not return after context cancel")
	}

	if !called.Load() {
		t.Error("OnShutdown was not called")
	}
}

func TestRun_PortInUse(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")

	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	t.Cleanup(func() { _ = ln.Close() })

	srv := New(Options{
		Addr:    ln.Addr().String(),
		Handler: http.NotFoundHandler(),
	})

	errCh := make(chan error, 1)

	go func() { errCh <- srv.Run(context.Background()) }()
	select {
	case err := <-errCh:
		if err == nil {
			t.Fatalf("Run() server started")
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("Run() did not return on port conflict")
	}
}
