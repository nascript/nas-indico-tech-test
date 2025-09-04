package orders

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"tech-test-recruitment/internal/config"
	"tech-test-recruitment/internal/db"
	"tech-test-recruitment/internal/shared"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestOversellPrevention tests that the system prevents overselling with 500 concurrent goroutines
func TestOversellPrevention(t *testing.T) {
	// Skip if no test database URL is provided
	cfg, err := config.Load()
	require.NoError(t, err)
	if cfg.DatabaseURL == "" {
		t.Skip("No database URL provided for integration test")
	}

	// Connect to test database
	database, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	require.NoError(t, err)
	defer database.Close()

	// Setup test data
	ctx := context.Background()
	productID := setupTestProduct(t, database, 100) // Product with 100 stock

	// Initialize database wrapper
	dbWrapper := &db.DB{Pool: database}
	
	// Initialize service
	repo := NewRepository(database)
	service := NewService(repo, dbWrapper)

	// Test parameters
	const numGoroutines = 500
	const orderQuantity = 1

	// Channels for coordination
	results := make(chan error, numGoroutines)
	var wg sync.WaitGroup

	// Start time for measuring
	startTime := time.Now()

	// Launch 500 concurrent order attempts
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()

			// Create order request
			req := &CreateOrderRequest{
				ProductID: int64(productID),
				Quantity:  orderQuantity,
				BuyerID:   fmt.Sprintf("buyer-%d", goroutineID),
			}

			// Attempt to create order
			_, err := service.CreateOrder(ctx, req)
			results <- err
		}(i)
	}

	// Wait for all goroutines to complete
	wg.Wait()
	close(results)

	// Analyze results
	successCount := 0
	outOfStockCount := 0
	otherErrorCount := 0

	for err := range results {
		if err == nil {
			successCount++
		} else if shared.IsAppError(err) {
			appErr := shared.GetAppError(err)
			if appErr.Code == shared.ErrCodeOutOfStock {
				outOfStockCount++
			} else {
				otherErrorCount++
				t.Logf("Unexpected app error: %v", err)
			}
		} else {
			otherErrorCount++
			t.Logf("Unexpected error: %v", err)
		}
	}

	// Verify results
	t.Logf("Test completed in %v", time.Since(startTime))
	t.Logf("Success: %d, Out of Stock: %d, Other Errors: %d", 
		successCount, outOfStockCount, otherErrorCount)

	// Assertions
	assert.Equal(t, 100, successCount, "Should have exactly 100 successful orders")
	assert.Equal(t, 400, outOfStockCount, "Should have 400 out-of-stock errors")
	assert.Equal(t, 0, otherErrorCount, "Should have no other errors")
	assert.Equal(t, numGoroutines, successCount+outOfStockCount+otherErrorCount, 
		"Total results should equal number of goroutines")

	// Verify final stock is 0
	product, err := service.GetProductByID(ctx, int64(productID))
	require.NoError(t, err)
	assert.Equal(t, 0, product.Stock, "Final stock should be 0")

	// Verify no negative stock
	assert.GreaterOrEqual(t, product.Stock, 0, "Stock should never be negative")
}

// TestConcurrentOrdersWithDifferentProducts tests concurrent orders for different products
func TestConcurrentOrdersWithDifferentProducts(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)
	if cfg.DatabaseURL == "" {
		t.Skip("No database URL provided for integration test")
	}

	database, err := db.New(cfg.DatabaseURL)
	require.NoError(t, err)
	defer database.Close()

	ctx := context.Background()
	repo := NewRepository(database.Pool)
	service := NewService(repo, database)

	// Setup multiple products
	product1ID := setupTestProduct(t, database.Pool, 50)
	product2ID := setupTestProduct(t, database.Pool, 75)
	product3ID := setupTestProduct(t, database.Pool, 25)

	productIDs := []int{product1ID, product2ID, product3ID}
	expectedStocks := []int{50, 75, 25}

	const numGoroutines = 300 // 100 per product
	results := make(chan error, numGoroutines)
	var wg sync.WaitGroup

	// Launch concurrent orders for different products
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()

			// Round-robin product selection
			productIndex := goroutineID % len(productIDs)
			productID := productIDs[productIndex]

			req := &CreateOrderRequest{
				ProductID: int64(productID),
				Quantity:  1,
				BuyerID:   fmt.Sprintf("buyer-%d", goroutineID),
			}

			_, err := service.CreateOrder(ctx, req)
			results <- err
		}(i)
	}

	wg.Wait()
	close(results)

	// Count results
	successCount := 0
	for err := range results {
		if err == nil {
			successCount++
		}
	}

	// Should have exactly the sum of all initial stocks
	expectedTotal := 50 + 75 + 25
	assert.Equal(t, expectedTotal, successCount)

	// Verify each product's final stock is 0
	for i, productID := range productIDs {
		product, err := service.GetProductByID(ctx, int64(productID))
		require.NoError(t, err)
		assert.Equal(t, 0, product.Stock, 
			"Product %d should have 0 stock, had initial stock %d", 
			productID, expectedStocks[i])
	}
}

// TestOrderCreationValidation tests order validation logic
func TestOrderCreationValidation(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err)
	if cfg.DatabaseURL == "" {
		t.Skip("No database URL provided for integration test")
	}

	database, err := db.New(cfg.DatabaseURL)
	require.NoError(t, err)
	defer database.Close()

	ctx := context.Background()
	repo := NewRepository(database.Pool)
	service := NewService(repo, database)

	productID := setupTestProduct(t, database.Pool, 10)

	tests := []struct {
		name        string
		request     *CreateOrderRequest
		expectedErr string
	}{
		{
			name: "valid order",
			request: &CreateOrderRequest{
				ProductID: int64(productID),
				Quantity:  1,
				BuyerID:   "test-buyer",
			},
			expectedErr: "",
		},
		{
			name: "zero quantity",
			request: &CreateOrderRequest{
				ProductID: int64(productID),
				Quantity:  0,
				BuyerID:   "test-buyer",
			},
			expectedErr: shared.ErrCodeInvalidInput,
		},
		{
			name: "negative quantity",
			request: &CreateOrderRequest{
				ProductID: int64(productID),
				Quantity:  -1,
				BuyerID:   "test-buyer",
			},
			expectedErr: shared.ErrCodeInvalidInput,
		},
		{
			name: "non-existent product",
			request: &CreateOrderRequest{
				ProductID: 99999,
				Quantity:  1,
				BuyerID:   "test-buyer",
			},
			expectedErr: shared.ErrCodeNotFound,
		},
	}

	for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				_, err := service.CreateOrder(ctx, tt.request)

				if tt.expectedErr == "" {
					assert.NoError(t, err)
				} else {
					assert.Error(t, err)
					if shared.IsAppError(err) {
						appErr := shared.GetAppError(err)
						assert.Equal(t, tt.expectedErr, appErr.Code)
					}
				}
			})
		}
}

// setupTestProduct creates a test product and returns its ID
func setupTestProduct(t *testing.T, db *pgxpool.Pool, stock int) int {
	ctx := context.Background()

	// Generate unique product SKU using test name and nanosecond timestamp
	productSKU := fmt.Sprintf("TEST_%s_%d", t.Name(), time.Now().UnixNano())

	query := `
		INSERT INTO products (sku, stock) 
		VALUES ($1, $2) 
		RETURNING id
	`

	var productID int
	err := db.QueryRow(ctx, query, productSKU, stock).Scan(&productID)
	require.NoError(t, err)

	return productID
}

// cleanupTestData removes test data (called in teardown)
func cleanupTestData(t *testing.T, db *pgxpool.Pool) {
	ctx := context.Background()

	// Clean up in reverse dependency order
	_, err := db.Exec(ctx, "DELETE FROM orders WHERE product_id IN (SELECT id FROM products WHERE sku LIKE 'TEST-SKU-%')")
	if err != nil {
		t.Logf("Warning: failed to cleanup orders: %v", err)
	}

	_, err = db.Exec(ctx, "DELETE FROM products WHERE sku LIKE 'TEST-SKU-%'")
	if err != nil {
		t.Logf("Warning: failed to cleanup products: %v", err)
	}
}