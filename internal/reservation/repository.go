package reservation

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) Create(ctx context.Context, in Reservation) (Reservation, error) {
	tx, err := r.db.Begin(ctx)
	var resv Reservation

	if err != nil {
		return Reservation{}, fmt.Errorf("begin: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	var remaining int

	err = tx.QueryRow(ctx,
		"UPDATE products SET stock = stock - $2, updated_at = NOW() WHERE id = $1 AND stock >= $2 RETURNING stock",
		in.ProductID,
		in.Quantity).Scan(&remaining)

	if errors.Is(err, pgx.ErrNoRows) {
		var availableProduct bool
		err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM products WHERE id = $1)", in.ProductID).Scan(&availableProduct)

		if err != nil {
			return Reservation{}, fmt.Errorf("exists: %w", err)
		}

		if availableProduct {
			return Reservation{}, ErrInsufficientStock
		}

		return Reservation{}, ErrProductNotFound

	} else if err != nil {
		return Reservation{}, fmt.Errorf("decrement stock: %w", err)
	}

	err = tx.QueryRow(ctx, "INSERT INTO reservations (product_id, customer_name, quantity, expires_at) VALUES ($1, $2, $3, $4) RETURNING id, product_id, customer_name, quantity, status, expires_at, created_at, updated_at", in.ProductID, in.CustomerName, in.Quantity, in.ExpiresAt).
		Scan(&resv.ID, &resv.ProductID, &resv.CustomerName, &resv.Quantity, &resv.Status, &resv.ExpiresAt, &resv.CreatedAt, &resv.UpdatedAt)

	if err != nil {
		return Reservation{}, fmt.Errorf("create reservation: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return Reservation{}, fmt.Errorf("commit: %w", err)
	}

	return resv, nil
}
