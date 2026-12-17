package worker

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

type Expirer interface {
	ExpireDue(ctx context.Context, limit int) (int, error)
}

type Expiry struct {
	store    Expirer
	interval time.Duration
	batch    int
	log      *slog.Logger
}

func NewExpiry(store Expirer, interval time.Duration, batch int, log *slog.Logger) (*Expiry, error) {

	if store == nil {
		return nil, errors.New("worker: store cannot be nil")
	}

	if interval <= 0 {
		return nil, errors.New("worker: interval must be positive")
	}

	if batch <= 0 {
		return nil, errors.New("worker: batch must be positive")
	}

	return &Expiry{
		store:    store,
		interval: interval,
		batch:    batch,
		log:      log,
	}, nil
}

func (e *Expiry) drain(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		n, err := e.store.ExpireDue(ctx, e.batch)

		if err != nil {
			if ctx.Err() != nil {
				return
			}
			e.log.ErrorContext(ctx, "expire reservations", "error", err)
			return
		}

		if n > 0 {
			e.log.InfoContext(ctx, "reservations expired", "expired", n)
		}

		if n < e.batch {
			return
		}

	}
}

func (e *Expiry) Run(ctx context.Context) {
	e.drain(ctx)

	ticker := time.NewTicker(e.interval)

	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			e.log.InfoContext(ctx, "expiry worker stopped")
			return
		case <-ticker.C:
			e.drain(ctx)
		}
	}
}
