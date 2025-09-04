package orders

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"tech-test-recruitment/internal/shared"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// TryDecrementStock atomically decrements product stock if sufficient stock is available
// Returns the new stock value and true if successful, or 0 and false if insufficient stock
func (r *Repository) TryDecrementStock(ctx context.Context, tx pgx.Tx, productID int64, quantity int) (int, bool, error) {
	const query = `
		UPDATE products 
		SET stock = stock - $1, updated_at = now() 
		WHERE id = $2 AND stock >= $1 
		RETURNING stock
	`

	var newStock int
	err := tx.QueryRow(ctx, query, quantity, productID).Scan(&newStock)
	if err != nil {
		if err == pgx.ErrNoRows {
			// No rows affected means insufficient stock
			return 0, false, nil
		}
		return 0, false, fmt.Errorf("failed to decrement stock: %w", err)
	}

	return newStock, true, nil
}

// CreateOrder creates a new order
func (r *Repository) CreateOrder(ctx context.Context, tx pgx.Tx, productID int64, quantity int, buyerID string) (*Order, error) {
	const query = `
		INSERT INTO orders (product_id, quantity, buyer_id, status, created_at)
		VALUES ($1, $2, $3, $4, now())
		RETURNING id, product_id, quantity, buyer_id, status, created_at
	`

	order := &Order{}
	err := tx.QueryRow(ctx, query, productID, quantity, buyerID, OrderStatusCreated).Scan(
		&order.ID,
		&order.ProductID,
		&order.Quantity,
		&order.BuyerID,
		&order.Status,
		&order.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	return order, nil
}

// GetOrderByID retrieves an order by ID
func (r *Repository) GetOrderByID(ctx context.Context, orderID int64) (*Order, error) {
	const query = `
		SELECT id, product_id, quantity, buyer_id, status, created_at
		FROM orders
		WHERE id = $1
	`

	order := &Order{}
	err := r.db.QueryRow(ctx, query, orderID).Scan(
		&order.ID,
		&order.ProductID,
		&order.Quantity,
		&order.BuyerID,
		&order.Status,
		&order.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, shared.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	return order, nil
}

// GetProductByID retrieves a product by ID
func (r *Repository) GetProductByID(ctx context.Context, productID int64) (*Product, error) {
	const query = `
		SELECT id, sku, stock, updated_at
		FROM products
		WHERE id = $1
	`

	product := &Product{}
	err := r.db.QueryRow(ctx, query, productID).Scan(
		&product.ID,
		&product.SKU,
		&product.Stock,
		&product.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, shared.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	return product, nil
}