package product

import (
	"errors"
	"time"
)

type Product struct {
	ID        int64     `json:"id"`
	SKU       string    `json:"sku"`
	Name      string    `json:"name"`
	Price     int64     `json:"price"`
	Stock     int       `json:"stock"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var ErrNotFound = errors.New("product not found")
var ErrDuplicateSKU = errors.New("sku number already exists")
var ErrInvalidInput = errors.New("invalid input")
