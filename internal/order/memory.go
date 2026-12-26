package order

import (
	"context"
	"errors"
	"sync"
)

type OrderRepository struct {
	mu     sync.RWMutex
	orders map[string]Order
}

func NewMemoryRepository() *OrderRepository {
	return &OrderRepository{
		orders: make(map[string]Order),
	}
}

func (or *OrderRepository) GetByID(_ context.Context, id string) (Order, error) {
	or.mu.Lock()
	defer or.mu.Unlock()

	if id == "" {
		return Order{}, errors.New("id is required")
	}

	order, ok := or.orders[id]

	if !ok {
		return Order{}, ErrNotFound
	}

	return order, nil
}

func (or *OrderRepository) Create(_ context.Context, order Order) error {
	or.mu.Lock()
	defer or.mu.Unlock()

	or.orders[order.ID] = order
	return nil
}

func (or *OrderRepository) List(_ context.Context) ([]Order, error) {
	or.mu.Lock()
	defer or.mu.Unlock()

	orders := make([]Order, len(or.orders))

	for _, order := range or.orders {
		orders = append(orders, order)
	}

	return orders, nil
}
