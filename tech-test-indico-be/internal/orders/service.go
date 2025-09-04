package orders

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"tech-test-recruitment/internal/shared"
)

type Service struct {
	repo *Repository
	db   DBInterface
}

// DBInterface defines the database interface for transactions
type DBInterface interface {
	WithTx(ctx context.Context, fn func(pgx.Tx) error) error
}

func NewService(repo *Repository, db DBInterface) *Service {
	return &Service{
		repo: repo,
		db:   db,
	}
}

// CreateOrder creates a new order with atomic stock decrement
// This prevents overselling by using a single atomic UPDATE operation
func (s *Service) CreateOrder(ctx context.Context, req *CreateOrderRequest) (*Order, error) {
	// Validate quantity
	if req.Quantity <= 0 {
		return nil, shared.NewAppError("INVALID_INPUT", "quantity must be greater than 0", fmt.Errorf("invalid quantity: %d", req.Quantity))
	}

	// Validate product exists first (outside transaction for better performance)
	_, err := s.repo.GetProductByID(ctx, req.ProductID)
	if err != nil {
		if shared.IsAppError(err) {
			return nil, err
		}
		return nil, shared.NewInternalError(fmt.Errorf("failed to validate product: %w", err))
	}

	var order *Order
	err = s.db.WithTx(ctx, func(tx pgx.Tx) error {
		// Atomically try to decrement stock
		// This single UPDATE with WHERE condition prevents race conditions
		newStock, success, err := s.repo.TryDecrementStock(ctx, tx, req.ProductID, req.Quantity)
		if err != nil {
			return fmt.Errorf("failed to decrement stock: %w", err)
		}

		if !success {
			// Insufficient stock - return specific error
			return shared.ErrOutOfStock
		}

		// Stock successfully decremented, create the order
		order, err = s.repo.CreateOrder(ctx, tx, req.ProductID, req.Quantity, req.BuyerID)
		if err != nil {
			return fmt.Errorf("failed to create order: %w", err)
		}

		// Log successful stock decrement for monitoring
		// In production, you might want to use structured logging
		_ = newStock // newStock can be used for logging

		return nil
	})

	if err != nil {
		// Check if it's our specific out of stock error
		if shared.IsAppError(err) {
			return nil, err
		}
		return nil, shared.NewInternalError(err)
	}

	return order, nil
}

// GetOrderByID retrieves an order by ID
func (s *Service) GetOrderByID(ctx context.Context, orderID int64) (*Order, error) {
	order, err := s.repo.GetOrderByID(ctx, orderID)
	if err != nil {
		if shared.IsAppError(err) {
			return nil, err
		}
		return nil, shared.NewInternalError(fmt.Errorf("failed to get order: %w", err))
	}

	return order, nil
}

// GetProductByID retrieves a product by ID
func (s *Service) GetProductByID(ctx context.Context, productID int64) (*Product, error) {
	product, err := s.repo.GetProductByID(ctx, productID)
	if err != nil {
		if shared.IsAppError(err) {
			return nil, err
		}
		return nil, shared.NewInternalError(fmt.Errorf("failed to get product: %w", err))
	}

	return product, nil
}