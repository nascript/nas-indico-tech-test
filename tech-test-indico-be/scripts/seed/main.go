package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	"tech-test-recruitment/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// Seeding configuration
	NUM_PRODUCTS     = 100
	NUM_MERCHANTS    = 50
	NUM_TRANSACTIONS = 1000000
	BATCH_SIZE       = 1000

	// Transaction amount ranges (in cents)
	MIN_AMOUNT = 100    // $1.00
	MAX_AMOUNT = 500000 // $5000.00

	// Fee percentage range
	MIN_FEE_PERCENT = 1.5 // 1.5%
	MAX_FEE_PERCENT = 3.5 // 3.5%

	// Date range for transactions (last 90 days)
	DAYS_BACK = 90
)

type Product struct {
	ID    int
	SKU   string
	Stock int
}

type Transaction struct {
	MerchantID  string
	AmountCents int64
	FeeCents    int64
	Status      string
	PaidAt      time.Time
}

func main() {
	log.Println("Starting database seeding...")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	db, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Test connection
	ctx := context.Background()
	if err := db.Ping(ctx); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	log.Println("Database connection established")

	// Initialize random seed
	rand.Seed(time.Now().UnixNano())

	// Clear existing data
	log.Println("Clearing existing data...")
	if err := clearExistingData(ctx, db); err != nil {
		log.Fatalf("Failed to clear existing data: %v", err)
	}

	// Seed products
	log.Printf("Seeding %d products...", NUM_PRODUCTS)
	products, err := seedProducts(ctx, db)
	if err != nil {
		log.Fatalf("Failed to seed products: %v", err)
	}
	log.Printf("Successfully seeded %d products", len(products))

	// Generate merchants
	log.Printf("Generating %d merchants...", NUM_MERCHANTS)
	merchants := generateMerchants()
	log.Printf("Generated %d merchants", len(merchants))

	// Seed transactions
	log.Printf("Seeding %d transactions...", NUM_TRANSACTIONS)
	if err := seedTransactions(ctx, db, merchants); err != nil {
		log.Fatalf("Failed to seed transactions: %v", err)
	}
	log.Printf("Successfully seeded %d transactions", NUM_TRANSACTIONS)

	log.Println("Database seeding completed successfully!")
	log.Printf("Summary:")
	log.Printf("- Products: %d", NUM_PRODUCTS)
	log.Printf("- Merchants: %d", NUM_MERCHANTS)
	log.Printf("- Transactions: %d", NUM_TRANSACTIONS)
	log.Printf("- Date range: %s to %s", 
		time.Now().AddDate(0, 0, -DAYS_BACK).Format("2006-01-02"),
		time.Now().Format("2006-01-02"))
}

func clearExistingData(ctx context.Context, db *pgxpool.Pool) error {
	// Clear in reverse dependency order
	tables := []string{"settlements", "jobs", "transactions", "orders", "products"}
	
	for _, table := range tables {
		_, err := db.Exec(ctx, fmt.Sprintf("TRUNCATE TABLE %s CASCADE", table))
		if err != nil {
			return fmt.Errorf("failed to truncate %s: %w", table, err)
		}
	}
	
	return nil
}

func seedProducts(ctx context.Context, db *pgxpool.Pool) ([]Product, error) {
	products := make([]Product, 0, NUM_PRODUCTS)
	
	// Product categories for realistic SKUs
	categories := []string{
		"ELEC", "CLTH", "BOOK", "HOME", "SPRT", 
		"BEAU", "TOYS", "FOOD", "HLTH", "AUTO",
	}
	
	items := []string{
		"PREM", "STND", "BASC", "DELX", "PRO", 
		"MINI", "MAX", "ULTR", "SUPR", "MEGA",
	}

	for i := 1; i <= NUM_PRODUCTS; i++ {
		category := categories[rand.Intn(len(categories))]
		item := items[rand.Intn(len(items))]
		sku := fmt.Sprintf("%s-%s-%03d", category, item, i)
		stock := rand.Intn(1000) + 100 // 100-1099 stock

		product := Product{
			ID:    i,
			SKU:   sku,
			Stock: stock,
		}

		// Insert product - only use columns that exist in schema
		query := `INSERT INTO products (sku, stock) VALUES ($1, $2) RETURNING id`
		err := db.QueryRow(ctx, query, product.SKU, product.Stock).Scan(&product.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to insert product %d: %w", i, err)
		}

		products = append(products, product)
	}

	return products, nil
}

func generateMerchants() []string {
	merchants := make([]string, 0, NUM_MERCHANTS)
	
	// Generate realistic merchant IDs
	prefixes := []string{"MERCH", "STORE", "SHOP", "VENDOR", "RETAIL"}
	
	for i := 1; i <= NUM_MERCHANTS; i++ {
		prefix := prefixes[rand.Intn(len(prefixes))]
		merchantID := fmt.Sprintf("%s_%04d", prefix, i)
		merchants = append(merchants, merchantID)
	}
	
	return merchants
}

func seedTransactions(ctx context.Context, db *pgxpool.Pool, merchants []string) error {
	// Prepare batch insert
	query := `
		INSERT INTO transactions (merchant_id, amount_cents, fee_cents, status, paid_at) 
		VALUES ($1, $2, $3, $4, $5)
	`

	// Generate date range
	startDate := time.Now().AddDate(0, 0, -DAYS_BACK)
	endDate := time.Now()
	dateRange := endDate.Sub(startDate)

	// Process in batches
	for batch := 0; batch < NUM_TRANSACTIONS/BATCH_SIZE; batch++ {
		// Begin transaction for batch
		tx, err := db.Begin(ctx)
		if err != nil {
			return fmt.Errorf("failed to begin transaction: %w", err)
		}

		for i := 0; i < BATCH_SIZE; i++ {
			transaction := generateRandomTransaction(merchants, startDate, dateRange)
			
			_, err := tx.Exec(ctx, query,
				transaction.MerchantID,
				transaction.AmountCents,
				transaction.FeeCents,
				transaction.Status,
				transaction.PaidAt,
			)
			if err != nil {
				tx.Rollback(ctx)
				return fmt.Errorf("failed to insert transaction: %w", err)
			}
		}

		// Commit batch
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("failed to commit batch: %w", err)
		}

		// Progress logging
		if (batch+1)%10 == 0 {
			log.Printf("Processed %d/%d batches (%d transactions)", 
				batch+1, NUM_TRANSACTIONS/BATCH_SIZE, (batch+1)*BATCH_SIZE)
		}
	}

	// Handle remaining transactions
	remaining := NUM_TRANSACTIONS % BATCH_SIZE
	if remaining > 0 {
		tx, err := db.Begin(ctx)
		if err != nil {
			return fmt.Errorf("failed to begin final transaction: %w", err)
		}

		for i := 0; i < remaining; i++ {
			transaction := generateRandomTransaction(merchants, startDate, dateRange)
			
			_, err := tx.Exec(ctx, query,
				transaction.MerchantID,
				transaction.AmountCents,
				transaction.FeeCents,
				transaction.Status,
				transaction.PaidAt,
			)
			if err != nil {
				tx.Rollback(ctx)
				return fmt.Errorf("failed to insert final transaction: %w", err)
			}
		}

		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("failed to commit final batch: %w", err)
		}
	}

	return nil
}

func generateRandomTransaction(merchants []string, startDate time.Time, dateRange time.Duration) Transaction {
	// Random merchant
	merchantID := merchants[rand.Intn(len(merchants))]

	// Random amount
	amountCents := int64(rand.Intn(MAX_AMOUNT-MIN_AMOUNT) + MIN_AMOUNT)

	// Random fee (percentage of amount)
	feePercent := MIN_FEE_PERCENT + rand.Float64()*(MAX_FEE_PERCENT-MIN_FEE_PERCENT)
	feeCents := int64(float64(amountCents) * feePercent / 100)

	// Random date within range
	randomDuration := time.Duration(rand.Int63n(int64(dateRange)))
	paidAt := startDate.Add(randomDuration)

	// Most transactions are PAID, but some might be other statuses
	status := "PAID"
	if rand.Float32() < 0.05 { // 5% chance of non-PAID status
		statuses := []string{"PENDING", "FAILED", "CANCELLED"}
		status = statuses[rand.Intn(len(statuses))]
	}

	return Transaction{
		MerchantID:  merchantID,
		AmountCents: amountCents,
		FeeCents:    feeCents,
		Status:      status,
		PaidAt:      paidAt,
	}
}