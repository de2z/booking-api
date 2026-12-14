package product

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/de2z/booking-api/core/database"
)

func newTestRepo(t *testing.T) *Repository {
	t.Helper()
	pwd := os.Getenv("DB_PASSWORD")
	if pwd == "" {
		t.Skip("skipping testing DB_PASSWORD not set")
	}

	username := os.Getenv("DB_USERNAME")
	db := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	if port == "" {
		port = "5432"
	}

	opts := database.Options{
		Host:           "localhost",
		Port:           port,
		Name:           db,
		User:           username,
		Password:       pwd,
		SSLMode:        "disable",
		MaxConns:       1,
		ConnectTimeout: 2 * time.Second,
	}
	ctx := t.Context()

	pool, err := database.Connect(ctx, opts)

	if err != nil {
		t.Fatalf("connect: %v", err)
	}

	t.Cleanup(pool.Close)

	_, err = pool.Exec(t.Context(), "TRUNCATE products RESTART IDENTITY CASCADE")

	if err != nil {
		t.Fatalf("truncate: %v", err)
	}

	return NewRepository(pool)

}

func TestRepository_Create(t *testing.T) {
	repo := newTestRepo(t)
	in := Product{SKU: "SKU-1", Name: "Indomie", Price: 3500, Stock: 100}
	got, err := repo.Create(t.Context(), in)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if got.ID <= 0 {
		t.Errorf("ID = %d, want > 0", got.ID)
	}

	if got.SKU != in.SKU {
		t.Errorf("SKU = %s, want = %s", got.SKU, in.SKU)
	}

	if got.Name != in.Name {
		t.Errorf("Name = %s, want = %s", got.Name, in.Name)
	}

	if got.Price != in.Price {
		t.Errorf("Price = %d, want = %d", got.Price, in.Price)
	}

	if got.Stock != in.Stock {
		t.Errorf("Stock = %d, want = %d", got.Stock, in.Stock)
	}
}

func TestRepository_GetByID(t *testing.T) {
	repo := newTestRepo(t)

	in := Product{SKU: "SKU-1", Name: "Indomie", Price: 3500, Stock: 100}
	created, err := repo.Create(t.Context(), in)

	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	product, err := repo.GetByID(t.Context(), created.ID)

	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if product.ID != created.ID {
		t.Errorf("ID = %d, want = %d", product.ID, created.ID)
	}

	if product.SKU != created.SKU {
		t.Errorf("SKU = %s, want = %s", product.SKU, created.SKU)
	}

	if product.Name != created.Name {
		t.Errorf("Name = %s, want = %s", product.Name, created.Name)
	}

	if product.Price != created.Price {
		t.Errorf("Price = %d, want = %d", product.Price, created.Price)
	}

	if product.Stock != created.Stock {
		t.Errorf("Stock = %d, want = %d", product.Stock, created.Stock)
	}
}

func TestRepository_GetByID_NotFound(t *testing.T) {
	repo := newTestRepo(t)

	_, err := repo.GetByID(t.Context(), 999)

	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want = %v", err, ErrNotFound)
	}

}
func TestRepository_Create_DuplicateSKU(t *testing.T) {
	repo := newTestRepo(t)
	in1 := Product{SKU: "SKU-1", Name: "Indomie", Price: 3500, Stock: 100}
	in2 := Product{SKU: "SKU-1", Name: "Indomie", Price: 3500, Stock: 100}

	_, err := repo.Create(t.Context(), in1)

	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	_, err = repo.Create(t.Context(), in2)

	if !errors.Is(err, ErrDuplicateSKU) {
		t.Errorf("error = %v, want = %v", err, ErrDuplicateSKU)
	}

}

func TestRepository_List(t *testing.T) {
	repo := newTestRepo(t)

	in1 := Product{SKU: "SKU-1", Name: "Indomie", Price: 3500, Stock: 100}
	in2 := Product{SKU: "SKU-2", Name: "Mie Sedap", Price: 3750, Stock: 100}
	_, err := repo.Create(t.Context(), in1)

	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	_, err = repo.Create(t.Context(), in2)

	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	p, err := repo.List(t.Context())

	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(p) != 2 {
		t.Errorf("List length = %d, want = %d", len(p), 2)
	}

}
