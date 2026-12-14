package product

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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

func (r *Repository) Create(ctx context.Context, p Product) (Product, error) {
	var pgErr *pgconn.PgError

	err := r.db.
		QueryRow(ctx, "INSERT INTO products (sku, name, price, stock) VALUES ($1, $2, $3, $4) RETURNING id, sku, name, price, stock, created_at, updated_at", p.SKU, p.Name, p.Price, p.Stock).
		Scan(&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt)

	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Product{}, ErrDuplicateSKU
	}

	if err != nil {
		return Product{}, fmt.Errorf("create: %w", err)
	}

	return p, err
}

func (r *Repository) GetByID(ctx context.Context, id int64) (Product, error) {
	var p Product

	err := r.db.QueryRow(ctx, "SELECT id, sku, name, price, stock, created_at, updated_at FROM products WHERE id = $1", id).
		Scan(&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrNotFound
	}

	if err != nil {
		return Product{}, fmt.Errorf("get product: %w", err)
	}

	return p, nil
}

func (r *Repository) List(ctx context.Context) ([]Product, error) {
	products := []Product{}

	rows, err := r.db.Query(ctx, "SELECT id, sku, name, price, stock, created_at, updated_at FROM products ORDER BY id DESC")
	if err != nil {
		return products, fmt.Errorf("list: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var p Product

		if err := rows.Scan(&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return products, fmt.Errorf("scan: %w", err)
		}

		products = append(products, p)

	}

	if err := rows.Err(); err != nil {
		return products, fmt.Errorf("rows: %w", err)
	}

	return products, nil
}
