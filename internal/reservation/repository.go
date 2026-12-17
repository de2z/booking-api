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

func (r *Repository) Pickup(ctx context.Context, id int64) (Reservation, error) {
	var resv Reservation

	err := r.db.QueryRow(ctx, "UPDATE reservations SET status = 'picked_up', updated_at = NOW() WHERE id = $1 AND status = 'pending' AND expires_at > NOW() RETURNING id, product_id, customer_name, quantity, status, expires_at, created_at, updated_at", id).
		Scan(&resv.ID, &resv.ProductID, &resv.CustomerName, &resv.Quantity, &resv.Status, &resv.ExpiresAt, &resv.CreatedAt, &resv.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			var exists bool
			err := r.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM reservations WHERE id = $1)", id).Scan(&exists)
			if err != nil {
				return Reservation{}, fmt.Errorf("exists: %w", err)
			}
			if exists {
				return Reservation{}, ErrInvalidState
			}
			return Reservation{}, ErrNotFound
		} else {
			return Reservation{}, fmt.Errorf("update picked up: %w", err)
		}
	}

	return resv, nil
}

func (r *Repository) Cancel(ctx context.Context, id int64) (Reservation, error) {
	var resv Reservation

	tx, err := r.db.Begin(ctx)

	if err != nil {
		return Reservation{}, fmt.Errorf("begin: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	err = tx.QueryRow(ctx, "UPDATE reservations SET status = 'cancelled', updated_at = NOW() WHERE id = $1 AND status = 'pending' RETURNING id, product_id, customer_name, quantity, status, expires_at, created_at, updated_at", id).
		Scan(&resv.ID, &resv.ProductID, &resv.CustomerName, &resv.Quantity, &resv.Status, &resv.ExpiresAt, &resv.CreatedAt, &resv.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			var exists bool
			err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM reservations WHERE id = $1)", id).Scan(&exists)
			if err != nil {
				return Reservation{}, fmt.Errorf("exists: %w", err)
			}
			if exists {
				return Reservation{}, ErrInvalidState
			}
			return Reservation{}, ErrNotFound
		} else {
			return Reservation{}, fmt.Errorf("cancel reservation: %w", err)
		}
	}

	tag, err := tx.Exec(ctx, "UPDATE products SET stock = stock + $2, updated_at = NOW() WHERE id = $1", resv.ProductID, resv.Quantity)
	if err != nil {
		return Reservation{}, fmt.Errorf("update product: %w", err)
	}

	if tag.RowsAffected() != 1 {
		return Reservation{}, fmt.Errorf("restore stock: product %d not found", resv.ProductID)
	}

	if err := tx.Commit(ctx); err != nil {
		return Reservation{}, fmt.Errorf("commit: %w", err)
	}

	return resv, nil
}

func (r *Repository) ExpireDue(ctx context.Context, limit int) (int, error) {
	tx, err := r.db.Begin(ctx)

	if err != nil {
		return 0, fmt.Errorf("begin: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }()
	type released struct {
		productID int64
		qty       int
	}

	rows, err := tx.Query(ctx, "UPDATE reservations SET status = 'expired', updated_at = NOW() WHERE id IN (SELECT id FROM reservations WHERE status = 'pending' AND expires_at <= NOW() ORDER BY expires_at LIMIT $1 FOR UPDATE SKIP LOCKED) RETURNING product_id, quantity", limit)

	var releases []released

	if err != nil {
		return 0, fmt.Errorf("update: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var res released

		if err := rows.Scan(&res.productID, &res.qty); err != nil {
			return 0, fmt.Errorf("scan: %w", err)
		}

		releases = append(releases, res)
	}

	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("rows: %w", err)
	}

	rows.Close()

	for _, res := range releases {
		tag, err := tx.Exec(ctx, "UPDATE products SET stock = stock + $2, updated_at = NOW() WHERE id = $1", res.productID, res.qty)
		if err != nil {
			return 0, fmt.Errorf("update product: %w", err)
		}

		if tag.RowsAffected() != 1 {
			return 0, fmt.Errorf("restock product: product %d not found", res.productID)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}

	return len(releases), nil
}
