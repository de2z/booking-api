package reservation

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type Store interface {
	Create(ctx context.Context, in Reservation) (Reservation, error)
	Pickup(ctx context.Context, id int64) (Reservation, error)
	Cancel(ctx context.Context, id int64) (Reservation, error)
}

type CreateInput struct {
	ProductID    int64  `json:"product_id"`
	CustomerName string `json:"customer_name"`
	Quantity     int    `json:"quantity"`
}

type Service struct {
	store Store
	ttl   time.Duration
	now   func() time.Time
}

func NewService(store Store, ttl time.Duration) *Service {
	return &Service{
		store: store,
		ttl:   ttl,
		now:   time.Now,
	}
}

func (s *Service) Create(ctx context.Context, in CreateInput) (Reservation, error) {

	in.CustomerName = strings.TrimSpace(in.CustomerName)

	if in.CustomerName == "" {
		return Reservation{}, fmt.Errorf("%w: customer_name is required", ErrInvalidInput)
	}

	if len(in.CustomerName) > 100 {
		return Reservation{}, fmt.Errorf("%w: customer_name must be at most 100 characters", ErrInvalidInput)
	}

	if in.Quantity <= 0 {
		return Reservation{}, fmt.Errorf("%w: quantity must be at least 1", ErrInvalidInput)
	}

	if in.ProductID <= 0 {
		return Reservation{}, fmt.Errorf("%w: product_id must be at least 1", ErrInvalidInput)
	}

	inResv := Reservation{
		ProductID:    in.ProductID,
		CustomerName: in.CustomerName,
		Quantity:     in.Quantity,
		ExpiresAt:    s.now().Add(s.ttl),
	}

	return s.store.Create(ctx, inResv)
}

func (s *Service) Pickup(ctx context.Context, id int64) (Reservation, error) {
	if id <= 0 {
		return Reservation{}, fmt.Errorf("%w: id must be at least 1", ErrInvalidInput)
	}

	return s.store.Pickup(ctx, id)
}

func (s *Service) Cancel(ctx context.Context, id int64) (Reservation, error) {
	if id <= 0 {
		return Reservation{}, fmt.Errorf("%w: id must be at least 1", ErrInvalidInput)
	}

	return s.store.Cancel(ctx, id)
}
