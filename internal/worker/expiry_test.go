package worker

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"
)

type fakeExpiry struct {
	result   []int
	err      error
	calls    atomic.Int32
	gotLimit atomic.Int32
}

func (f *fakeExpiry) ExpireDue(ctx context.Context, limit int) (int, error) {
	f.gotLimit.Store(int32(limit))
	i := int(f.calls.Add(1)) - 1
	if i >= len(f.result) {
		return 0, f.err
	}
	return f.result[i], f.err
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestExpiry_Drain_UntilBelowBatch(t *testing.T) {
	fake := &fakeExpiry{result: []int{100, 100, 30}}
	w, err := NewExpiry(fake, time.Minute, 100, discardLogger())

	if err != nil {
		t.Fatalf("NewExpiry() error = %v", err)
	}

	w.drain(t.Context())

	if got := fake.calls.Load(); got != 3 {
		t.Errorf("calls = %d, want = 3", got)
	}

	if got := fake.gotLimit.Load(); got != 100 {
		t.Errorf("gotLimit = %d, want = 100", got)
	}
}

func TestExpiry_Drain_EmptyOnce(t *testing.T) {
	fake := &fakeExpiry{result: nil}

	w, err := NewExpiry(fake, time.Minute, 100, discardLogger())

	if err != nil {
		t.Fatalf("NewExpiry() error = %v", err)
	}

	w.drain(t.Context())

	if got := fake.calls.Load(); got != 1 {
		t.Errorf("calls = %d, want = 1", got)
	}

}

func TestExpiry_Drain_StopsOnError(t *testing.T) {
	fake := &fakeExpiry{err: errors.New("db down")}

	w, err := NewExpiry(fake, time.Minute, 100, discardLogger())

	if err != nil {
		t.Fatalf("NewExpiry() error = %v", err)
	}

	w.drain(t.Context())

	if got := fake.calls.Load(); got != 1 {
		t.Errorf("calls = %d, want = 1", got)
	}
}

func TestExpiry_Drain_StopWhenCtxCancelled(t *testing.T) {
	fake := &fakeExpiry{result: []int{100, 100, 100, 100, 100, 100, 100, 100, 100, 100}}

	w, err := NewExpiry(fake, time.Minute, 100, discardLogger())

	if err != nil {
		t.Fatalf("NewExpiry() error = %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	w.drain(ctx)

	if got := fake.calls.Load(); got != 0 {
		t.Errorf("calls = %d, want = 0", got)
	}
}

func TestExpiry_Run_StopsOnCancel(t *testing.T) {
	fake := &fakeExpiry{result: []int{100, 100, 100, 100, 100, 100, 100, 100, 100, 100}}

	done := make(chan struct{})

	w, err := NewExpiry(fake, 10*time.Millisecond, 100, discardLogger())

	if err != nil {
		t.Fatalf("NewExpiry() error = %v", err)
	}

	ctx, cancel := context.WithCancel(t.Context())

	go func() {
		w.Run(ctx)
		close(done)
	}()

	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatalf("Run did not stop after cancel")
	}

	if got := fake.calls.Load(); got < 1 {
		t.Errorf("calls = %d, want >= 1", got)
	}
}

func TestNewExpiry_Invalid(t *testing.T) {
	tests := []struct {
		name     string
		store    Expirer
		interval time.Duration
		batch    int
	}{
		{name: "nil store", store: nil, interval: time.Minute, batch: 100},
		{name: "zero interval", store: &fakeExpiry{}, interval: 0, batch: 100},
		{name: "negative interval", store: &fakeExpiry{}, interval: -1, batch: 100},
		{name: "zero batch", store: &fakeExpiry{}, interval: time.Hour, batch: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			w, err := NewExpiry(test.store, test.interval, test.batch, discardLogger())

			if err == nil {
				t.Fatalf("NewExpiry error = nil, want error")
			}

			if w != nil {
				t.Errorf("NewExpiry worker = %v, want nil", w)
			}
		})
	}
}
