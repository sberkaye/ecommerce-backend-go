package order

import "errors"

type Order struct {
	ID string `json:"id"`
}

var (
	ErrNotFound = errors.New("order not found")
)
