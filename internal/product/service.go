package product

import (
	"context"
	"fmt"
	"strings"
)

type Store interface {
	Create(ctx context.Context, p Product) (Product, error)
	GetByID(ctx context.Context, id int64) (Product, error)
	List(ctx context.Context) ([]Product, error)
}

type CreateInput struct {
	SKU   string `json:"sku"`
	Name  string `json:"name"`
	Price int64  `json:"price"`
	Stock int    `json:"stock"`
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{
		store: store,
	}
}

func (s *Service) Create(ctx context.Context, in CreateInput) (Product, error) {
	in.SKU = strings.TrimSpace(in.SKU)
	in.Name = strings.TrimSpace(in.Name)

	if in.SKU == "" {
		return Product{}, fmt.Errorf("%w: sku is required", ErrInvalidInput)
	}

	if len(in.SKU) > 64 {
		return Product{}, fmt.Errorf("%w: sku must be at most 64 characters", ErrInvalidInput)
	}

	if in.Name == "" {
		return Product{}, fmt.Errorf("%w: name is required", ErrInvalidInput)
	}

	if in.Price < 0 {
		return Product{}, fmt.Errorf("%w: price must be >= 0", ErrInvalidInput)
	}

	if in.Stock < 0 {
		return Product{}, fmt.Errorf("%w: stock must be >= 0", ErrInvalidInput)
	}

	product := Product{
		SKU:   in.SKU,
		Name:  in.Name,
		Price: in.Price,
		Stock: in.Stock,
	}

	return s.store.Create(ctx, product)
}

func (s *Service) GetByID(ctx context.Context, id int64) (Product, error) {
	if id <= 0 {
		return Product{}, fmt.Errorf("%w: id must be at least 1", ErrInvalidInput)
	}

	return s.store.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]Product, error) {
	return s.store.List(ctx)
}
