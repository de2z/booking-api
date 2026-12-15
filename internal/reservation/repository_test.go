package reservation

import (
	"errors"
	"os"
	"sync"
	"sync/atomic"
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
		MaxConns:       20,
		ConnectTimeout: 2 * time.Second,
	}
	ctx := t.Context()

	pool, err := database.Connect(ctx, opts)

	if err != nil {
		t.Fatalf("connect: %v", err)
	}

	t.Cleanup(pool.Close)

	_, err = pool.Exec(t.Context(), "TRUNCATE reservations RESTART IDENTITY CASCADE")

	if err != nil {
		t.Fatalf("truncate: %v", err)
	}

	_, err = pool.Exec(t.Context(), "TRUNCATE products RESTART IDENTITY CASCADE")

	if err != nil {
		t.Fatalf("truncate: %v", err)
	}
	return NewRepository(pool)

}

func seedProduct(t *testing.T, repo *Repository, stock int) int64 {
	t.Helper()
	var id int64
	err := repo.db.QueryRow(t.Context(), "INSERT INTO products (sku, name, price, stock) VALUES ('sku-01', 'indomie', 3500, $1) RETURNING id", stock).Scan(&id)
	if err != nil {
		t.Fatalf("seed product: %v", err)
	}
	return id
}

func stockOf(t *testing.T, repo *Repository, id int64) int {
	t.Helper()
	var stock int
	err := repo.db.QueryRow(t.Context(), "SELECT stock FROM products WHERE id = $1", id).Scan(&stock)
	if err != nil {
		t.Fatalf("stock of: %v", err)
	}
	return stock
}

func seedReservation(t *testing.T, repo *Repository, productID int64, qty int, expires time.Time) Reservation {
	t.Helper()
	resv, err := repo.Create(t.Context(), Reservation{ProductID: productID, CustomerName: "budi", Quantity: qty, ExpiresAt: expires})

	if err != nil {
		t.Fatalf("seed reservation: %v", err)
	}

	return resv
}

func TestRepository_Create_OK(t *testing.T) {
	repo := newTestRepo(t)
	productID := seedProduct(t, repo, 10)

	in := Reservation{ProductID: productID, CustomerName: "test", Quantity: 3, ExpiresAt: time.Now().Add(time.Hour)}

	resv, err := repo.Create(t.Context(), in)

	if err != nil {
		t.Fatalf("Create error = %v", err)
	}

	if resv.Status != StatusPending {
		t.Errorf("status = %s, want = %s", resv.Status, StatusPending)
	}

	if resv.ID <= 0 {
		t.Errorf("id = %d, want > 0", resv.ID)
	}
	stockP := stockOf(t, repo, productID)
	if stockP != 7 {
		t.Errorf("stock of = %d, want = 7", stockP)
	}

	if resv.CustomerName != in.CustomerName {
		t.Errorf("name = %s, want = %s", resv.CustomerName, in.CustomerName)
	}

	if resv.Quantity != in.Quantity {
		t.Errorf("quantity = %d, want = %d", resv.Quantity, in.Quantity)
	}
}

func TestRepository_Create_InsufficientStock(t *testing.T) {
	repo := newTestRepo(t)

	productID := seedProduct(t, repo, 2)

	in := Reservation{ProductID: productID, CustomerName: "test", Quantity: 3, ExpiresAt: time.Now().Add(time.Hour)}

	_, err := repo.Create(t.Context(), in)

	if !errors.Is(err, ErrInsufficientStock) {
		t.Errorf("Create error = %v, want = %v", err, ErrInsufficientStock)
	}

	stockP := stockOf(t, repo, productID)
	if stockP != 2 {
		t.Errorf("stock of = %d, want = 2", stockP)
	}
}

func TestRepository_Create_ProductNotFound(t *testing.T) {
	repo := newTestRepo(t)

	in := Reservation{ProductID: 99, CustomerName: "test", Quantity: 3, ExpiresAt: time.Now().Add(time.Hour)}

	_, err := repo.Create(t.Context(), in)

	if !errors.Is(err, ErrProductNotFound) {
		t.Errorf("Create error = %v, want = %v", err, ErrProductNotFound)
	}

}

func TestRepository_Create_RollbackOnInsertFail(t *testing.T) {
	repo := newTestRepo(t)

	productID := seedProduct(t, repo, 10)

	in := Reservation{ProductID: productID, CustomerName: "test", Quantity: -1, ExpiresAt: time.Now().Add(time.Hour)}

	_, err := repo.Create(t.Context(), in)

	if err == nil {
		t.Errorf("Create error = nil")
	}

	stockP := stockOf(t, repo, productID)

	if stockP != 10 {
		t.Errorf("stock = %d, want = 10", stockP)
	}
}

func TestRepository_Create_NoOverselling(t *testing.T) {
	repo := newTestRepo(t)
	stock := 10
	workers := 50
	productID := seedProduct(t, repo, stock)

	var wg sync.WaitGroup
	var success, insufficient atomic.Int32

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := repo.Create(t.Context(), Reservation{ProductID: productID, CustomerName: "test", Quantity: 1, ExpiresAt: time.Now().Add(time.Hour)})
			switch {
			case err == nil:
				success.Add(1)
			case errors.Is(err, ErrInsufficientStock):
				insufficient.Add(1)
			default:
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	wg.Wait()

	if success.Load() != int32(stock) {
		t.Errorf("success = %d, want = %d", success.Load(), stock)
	}

	if insufficient.Load() != int32(workers-stock) {
		t.Errorf("insufficient = %d, want = %d", insufficient.Load(), workers-stock)
	}
	stockP := stockOf(t, repo, productID)
	if stockP != 0 {
		t.Errorf("final stock = %d, want = 0", stockP)
	}
	var count int
	err := repo.db.QueryRow(t.Context(), "SELECT COUNT(*) FROM reservations WHERE product_id = $1", productID).Scan(&count)
	if err != nil {
		t.Fatalf("count error: %v", err)
	}

	if count != stock {
		t.Errorf("total = %d, want = %d", count, stock)
	}
}

func TestRepository_Pickup_OK(t *testing.T) {
	repo := newTestRepo(t)

	productID := seedProduct(t, repo, 10)

	resv := seedReservation(t, repo, productID, 3, time.Now().Add(60*time.Minute))

	resvPickup, err := repo.Pickup(t.Context(), resv.ID)

	if err != nil {
		t.Fatalf("Pickup error = %v", err)
	}

	if resvPickup.Status != StatusPickedUp {
		t.Errorf("status = %s, want = %s", resvPickup.Status, StatusPickedUp)
	}

	stockP := stockOf(t, repo, productID)

	if stockP != 7 {
		t.Errorf("stock = %d, want = 7", stockP)
	}

}

func TestRepository_Pickup_NotFound(t *testing.T) {
	repo := newTestRepo(t)

	_, err := repo.Pickup(t.Context(), 9999)

	if err == nil {
		t.Fatalf("Pickup error = nil, want error")
	}

	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want = %v", err, ErrNotFound)
	}

}

func TestRepository_Pickup_Expired(t *testing.T) {
	repo := newTestRepo(t)

	productID := seedProduct(t, repo, 10)

	resv := seedReservation(t, repo, productID, 3, time.Now().Add(-1*time.Minute))

	_, err := repo.Pickup(t.Context(), resv.ID)

	if err == nil {
		t.Fatalf("Pickup error = nil, want error")
	}

	if !errors.Is(err, ErrInvalidState) {
		t.Errorf("error = %v, want = %v", err, ErrInvalidState)
	}

}

func TestRepository_Pickup_AfterCancel(t *testing.T) {
	repo := newTestRepo(t)

	productID := seedProduct(t, repo, 10)

	resv := seedReservation(t, repo, productID, 3, time.Now().Add(60*time.Minute))

	_, err := repo.Cancel(t.Context(), resv.ID)

	if err != nil {
		t.Fatalf("cancel: %v", err)
	}

	_, err = repo.Pickup(t.Context(), resv.ID)

	if err == nil {
		t.Fatalf("Pickup error = nil, want error")
	}

	if !errors.Is(err, ErrInvalidState) {
		t.Errorf("error = %v, want = %v", err, ErrInvalidState)
	}

}

func TestRepository_Cancel_OK(t *testing.T) {
	repo := newTestRepo(t)

	productID := seedProduct(t, repo, 10)

	resv := seedReservation(t, repo, productID, 3, time.Now().Add(60*time.Minute))

	resvCancel, err := repo.Cancel(t.Context(), resv.ID)

	if err != nil {
		t.Fatalf("Cancel error = %v", err)
	}

	if resvCancel.Status != StatusCancelled {
		t.Errorf("status = %s, want = %s", resvCancel.Status, StatusCancelled)
	}

	stockP := stockOf(t, repo, productID)

	if stockP != 10 {
		t.Errorf("stock = %d, want = 10", stockP)
	}

}

func TestRepository_Cancel_Twice(t *testing.T) {
	repo := newTestRepo(t)

	productID := seedProduct(t, repo, 10)

	resv := seedReservation(t, repo, productID, 3, time.Now().Add(60*time.Minute))

	_, err := repo.Cancel(t.Context(), resv.ID)

	if err != nil {
		t.Fatalf("Cancel error = %v", err)
	}

	_, err = repo.Cancel(t.Context(), resv.ID)

	if err == nil {
		t.Fatalf("Cancel twice error = nil, want error")
	}

	if !errors.Is(err, ErrInvalidState) {
		t.Errorf("error = %v, want = %v", err, ErrInvalidState)
	}

	stockP := stockOf(t, repo, productID)

	if stockP != 10 {
		t.Errorf("stock = %d, want = 10", stockP)
	}

}

func TestRepository_Cancel_AfterPickup(t *testing.T) {
	repo := newTestRepo(t)

	productID := seedProduct(t, repo, 10)

	resv := seedReservation(t, repo, productID, 3, time.Now().Add(60*time.Minute))

	_, err := repo.Pickup(t.Context(), resv.ID)

	if err != nil {
		t.Fatalf("Pickup error = %v", err)
	}

	_, err = repo.Cancel(t.Context(), resv.ID)

	if err == nil {
		t.Fatalf("Cancel after pickup error = nil, want error")
	}

	if !errors.Is(err, ErrInvalidState) {
		t.Errorf("error = %v, want = %v", err, ErrInvalidState)
	}

	stockP := stockOf(t, repo, productID)

	if stockP != 7 {
		t.Errorf("stock = %d, want = 7", stockP)
	}

}

func TestRepository_Cancel_NotFound(t *testing.T) {
	repo := newTestRepo(t)

	_, err := repo.Cancel(t.Context(), 9999)

	if err == nil {
		t.Fatalf("Cancel error = nil, want error")
	}

	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want = %v", err, ErrNotFound)
	}

}

func TestRepository_Cancel_Concurrent(t *testing.T) {
	repo := newTestRepo(t)
	stock := 10
	workers := 10
	productID := seedProduct(t, repo, stock)
	resv := seedReservation(t, repo, productID, 3, time.Now().Add(30*time.Minute))

	var wg sync.WaitGroup
	var success, invalid atomic.Int32

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := repo.Cancel(t.Context(), resv.ID)
			switch {
			case err == nil:
				success.Add(1)
			case errors.Is(err, ErrInvalidState):
				invalid.Add(1)
			default:
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	wg.Wait()

	stockP := stockOf(t, repo, productID)

	if success.Load() != 1 {
		t.Errorf("success = %d, want = 1", success.Load())
	}

	if invalid.Load() != 9 {
		t.Errorf("invalid = %d, want = 9", invalid.Load())
	}

	if stockP != 10 {
		t.Errorf("stock = %d, want = 10", stockP)
	}
}
