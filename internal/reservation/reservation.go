package reservation

import (
	"errors"
	"time"
)

const (
	StatusPending   = "pending"
	StatusPickedUp  = "picked_up"
	StatusCancelled = "cancelled"
	StatusExpired   = "expired"
)

type Reservation struct {
	ID           int64     `json:"id"`
	ProductID    int64     `json:"product_id"`
	CustomerName string    `json:"customer_name"`
	Quantity     int       `json:"quantity"`
	Status       string    `json:"status"`
	ExpiresAt    time.Time `json:"expires_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

var ErrNotFound = errors.New("reservation not found")
var ErrProductNotFound = errors.New("product not found")
var ErrInsufficientStock = errors.New("insufficient stock")
var ErrInvalidInput = errors.New("invalid input")
var ErrInvalidState = errors.New("invalid reservation state")
