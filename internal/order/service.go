package order

import (
	"context"
	"fmt"
	"uuid"
)

type Repository interface {
	Create(ctx context.Context, order Order) error
	ByID(ctx context.Context, id string) (Order, error)
	List(ctx context.Context) ([]Order, error)
}

type OrderService struct {
	repo Repository
}

func NewService(repo Repository) *OrderService {
	return &OrderService{
		repo: repo,
	}
}

func (os *OrderService) Get(ctx context.Context, id string) (Order, error) {
	return os.repo.ByID(ctx, id)
}

func (os *OrderService) List(ctx context.Context) ([]Order, error) {
	return os.repo.List(ctx)
}

func (os *OrderService) Create(ctx context.Context, req CreateOrderRequest) (Order, error) {
	if req.Price == 0.0 {
		return Order{}, ErrPriceRequired
	}

	id := uuid.New().String()
	newOrder := Order{
		ID:    id,
		Price: req.Price,
	}

	if err := os.repo.Create(ctx, newOrder); err != nil {
		return Order{}, fmt.Errorf("error in create order: %w", err)
	}

	return newOrder, nil
}
