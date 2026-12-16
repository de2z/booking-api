package reservation

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type fakeStore struct {
	created     Reservation
	createCalls int
	err         error
	gotID       int64
	calls       int
}

func (f *fakeStore) Create(ctx context.Context, p Reservation) (Reservation, error) {
	f.createCalls++
	f.created = p
	p.ID = 1
	return p, f.err
}

func (f *fakeStore) Pickup(ctx context.Context, id int64) (Reservation, error) {
	f.gotID = id
	f.calls++
	return Reservation{ID: id}, f.err
}

func (f *fakeStore) Cancel(ctx context.Context, id int64) (Reservation, error) {
	f.gotID = id
	f.calls++
	return Reservation{ID: id}, f.err
}

func TestService_Create_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(in *CreateInput)
		wantMsg string
	}{
		{"customer name empty", func(in *CreateInput) { in.CustomerName = "" }, "customer_name is required"},
		{"customer name space", func(in *CreateInput) { in.CustomerName = " " }, "customer_name is required"},
		{"product_id is negative", func(in *CreateInput) { in.ProductID = -1 }, "product_id must be at least 1"},
		{"quantity is negative", func(in *CreateInput) { in.Quantity = -1 }, "quantity must be at least 1"},
		{"product_id is 0", func(in *CreateInput) { in.ProductID = 0 }, "product_id must be at least 1"},
		{"quantity is 0", func(in *CreateInput) { in.Quantity = 0 }, "quantity must be at least 1"},
		{"customer name to long", func(in *CreateInput) { in.CustomerName = strings.Repeat("a", 101) }, "customer_name must be at most 100 characters"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := &fakeStore{}
			in := CreateInput{CustomerName: " budi ", ProductID: 1, Quantity: 3}
			fixed := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
			svc := NewService(store, 30*time.Minute)
			svc.now = func() time.Time { return fixed }
			test.modify(&in)

			_, err := svc.Create(t.Context(), in)
			if err == nil {
				t.Fatalf("Create error = nil")
			}

			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("errors = %v, want = %v", err, ErrInvalidInput)
			}

			if !strings.Contains(err.Error(), test.wantMsg) {
				t.Errorf("errorMsg = %q, want = %q", err.Error(), test.wantMsg)
			}

			if store.createCalls != 0 {
				t.Errorf("createCalls = %d, want 0 (invalid input must not reach store)", store.createCalls)
			}
		})
	}
}

func TestService_Create_Valid(t *testing.T) {
	valid := CreateInput{CustomerName: " budi ", ProductID: 1, Quantity: 3}

	store := &fakeStore{}
	fixed := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	svc := NewService(store, 30*time.Minute)
	svc.now = func() time.Time { return fixed }

	_, err := svc.Create(t.Context(), valid)

	if err != nil {
		t.Fatalf("error = %v", err)
	}

	if store.created.CustomerName != "budi" {
		t.Errorf("customer_name = %q, want = %q", store.created.CustomerName, "budi")
	}

	if store.created.Quantity != 3 {
		t.Errorf("quantity = %d, want = %d", store.created.Quantity, 3)
	}

	if store.created.ProductID != 1 {
		t.Errorf("product_id = %d, want = %d", store.created.ProductID, 1)
	}

	if !store.created.ExpiresAt.Equal(fixed.Add(30 * time.Minute)) {
		t.Errorf("expires_at = %v, want %v", store.created.ExpiresAt, fixed.Add(30*time.Minute))
	}

	if store.createCalls != 1 {
		t.Errorf("store.createCalls = %d, want = 1", store.createCalls)
	}
}

func TestService_Create_StoreError(t *testing.T) {
	valid := CreateInput{CustomerName: " budi ", ProductID: 1, Quantity: 99}

	store := &fakeStore{err: ErrInsufficientStock}
	fixed := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	svc := NewService(store, 30*time.Minute)
	svc.now = func() time.Time { return fixed }

	_, err := svc.Create(t.Context(), valid)

	if err == nil {
		t.Fatalf("Create error = nil, want error")
	}

	if !errors.Is(err, ErrInsufficientStock) {
		t.Errorf("error = %v, want = %v", err, ErrInsufficientStock)
	}

}

func TestService_Pickup_InvalidID(t *testing.T) {
	store := &fakeStore{}
	svc := NewService(store, 30*time.Minute)

	_, err := svc.Pickup(t.Context(), 0)

	if err == nil {
		t.Fatalf("Pickup error = nil, want error")
	}

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("error = %v, want = %v", err, ErrInvalidInput)
	}

	if store.calls != 0 {
		t.Errorf("store.calls = %d, want = 0", store.calls)
	}
}

func TestService_Pickup_ValidID(t *testing.T) {
	store := &fakeStore{}
	svc := NewService(store, 30*time.Minute)
	_, err := svc.Pickup(t.Context(), 7)

	if err != nil {
		t.Fatalf("Pickup error = %v", err)
	}

	if store.gotID != 7 {
		t.Errorf("store.gotID = %d, want = 7", store.gotID)
	}
}

func TestService_Pickup_StoreError(t *testing.T) {
	store := &fakeStore{err: ErrInvalidState}
	svc := NewService(store, 30*time.Minute)
	_, err := svc.Pickup(t.Context(), 7)

	if err == nil {
		t.Fatalf("Pickup error = nil, want error")
	}

	if !errors.Is(err, ErrInvalidState) {
		t.Errorf("error = %v, want = %v", err, ErrInvalidState)
	}
}

func TestService_Cancel_InvalidID(t *testing.T) {
	store := &fakeStore{}
	svc := NewService(store, 30*time.Minute)
	_, err := svc.Cancel(t.Context(), 0)

	if err == nil {
		t.Fatalf("Cancel error = nil, want error")
	}

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("error = %v, want = %v", err, ErrInvalidInput)
	}

	if store.calls != 0 {
		t.Errorf("store.calls = %d, want = 0", store.calls)
	}
}

func TestService_Cancel_ValidID(t *testing.T) {
	store := &fakeStore{}
	svc := NewService(store, 30*time.Minute)
	_, err := svc.Cancel(t.Context(), 7)

	if err != nil {
		t.Fatalf("Cancel error = %v", err)
	}

	if store.gotID != 7 {
		t.Errorf("store.gotID = %d, want = 7", store.gotID)
	}
}

func TestService_Cancel_StoreError(t *testing.T) {
	store := &fakeStore{err: ErrInvalidState}
	svc := NewService(store, 30*time.Minute)
	_, err := svc.Cancel(t.Context(), 7)

	if err == nil {
		t.Fatalf("Cancel error = nil, want error")
	}

	if !errors.Is(err, ErrInvalidState) {
		t.Errorf("error = %v, want = %v", err, ErrInvalidState)
	}
}
