package product

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeStore struct {
	created     Product
	createCalls int
}

func (f *fakeStore) Create(ctx context.Context, p Product) (Product, error) {
	f.createCalls++
	f.created = p
	p.ID = 1
	return p, nil
}

func (f *fakeStore) GetByID(ctx context.Context, id int64) (Product, error) {
	return Product{}, nil
}

func (f *fakeStore) List(ctx context.Context) ([]Product, error) {
	return []Product{}, nil
}

func TestService_Create_Invalid(t *testing.T) {

	valid := CreateInput{SKU: "sku-1", Name: "indomie", Price: 3500, Stock: 100}

	tests := []struct {
		name    string
		modify  func(in *CreateInput)
		wantMsg string
	}{
		{
			"sku empty", func(in *CreateInput) { in.SKU = "" }, "sku is required",
		},
		{
			"sku too long", func(in *CreateInput) { in.SKU = strings.Repeat("a", 65) }, "sku must be at most 64 characters",
		},
		{
			"name empty", func(in *CreateInput) { in.Name = "" }, "name is required",
		},
		{
			"price negative", func(in *CreateInput) { in.Price = -1 }, "price must be >= 0",
		},
		{
			"stock negative", func(in *CreateInput) { in.Stock = -1 }, "stock must be >= 0",
		},
		{
			"sku only spaces", func(in *CreateInput) { in.SKU = " " }, "sku is required",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			in := valid
			test.modify(&in)
			store := &fakeStore{}
			svc := NewService(store)

			_, err := svc.Create(t.Context(), in)

			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("errors = %v, want = %v", err, ErrInvalidInput)
			}

			if !strings.Contains(err.Error(), test.wantMsg) {
				t.Errorf("errorMsg = %s, want = %s", err.Error(), test.wantMsg)
			}

			if store.createCalls != 0 {
				t.Errorf("createCalls = %d, want 0 (invalid input must not reach store)", store.createCalls)
			}
		})
	}
}

func TestService_Create_Valid(t *testing.T) {

	valid := CreateInput{SKU: " sku-1 ", Name: " indomie ", Price: 3500, Stock: 100}

	store := &fakeStore{}
	svc := NewService(store)

	created, err := svc.Create(t.Context(), valid)

	if err != nil {
		t.Fatalf("error = %v", err)
	}

	if created.SKU != "sku-1" {
		t.Errorf("sku = %s, want = %s", created.SKU, "sku-1")
	}

	if created.Name != "indomie" {
		t.Errorf("name = %s, want = %s", created.Name, "indomie")
	}

	if created.Price != valid.Price {
		t.Errorf("price = %d, want = %d", created.Price, valid.Price)
	}

	if created.Stock != valid.Stock {
		t.Errorf("stock = %d, want = %d", created.Stock, valid.Stock)
	}

	if store.createCalls != 1 {
		t.Errorf("store.createCalls = %d, want = 1", store.createCalls)
	}
}

func TestService_Get_InvalidID(t *testing.T) {
	store := &fakeStore{}
	svc := NewService(store)

	_, err := svc.GetByID(t.Context(), 0)
	errWant := "id must be at least 1"

	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("error = %v, want = %v", err, ErrInvalidInput)
	}

	if !strings.Contains(err.Error(), errWant) {
		t.Errorf("errorMsg = %s, want = %s", err.Error(), errWant)
	}
}
