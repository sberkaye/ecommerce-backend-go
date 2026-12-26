package order

import "errors"

var (
	ErrNotFound      = errors.New("order not found")
	ErrPriceRequired = errors.New("price cannot be 0")
)

type Order struct {
	ID    string  `json:"id"`
	Price float32 `json:"price"`
}

type CreateOrderRequest struct {
	Price float32 `json:"price"`
}
