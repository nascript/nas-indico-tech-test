package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tech-test-recruitment/internal/config"
	"tech-test-recruitment/internal/db"
	apphttp "tech-test-recruitment/internal/http"
	"tech-test-recruitment/internal/jobs"
	"tech-test-recruitment/internal/orders"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Set Gin mode
	gin.SetMode(cfg.GinMode)

	// Initialize database
	database, err := db.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Test database connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := database.HealthCheck(ctx); err != nil {
		log.Fatalf("Database health check failed: %v", err)
	}
	log.Println("Database connection established successfully")

	// Ensure CSV directory exists
	if err := os.MkdirAll(cfg.CSVDir, 0755); err != nil {
		log.Fatalf("Failed to create CSV directory: %v", err)
	}

	// Initialize repositories
	ordersRepo := orders.NewRepository(database.Pool)
	jobsRepo := jobs.NewRepository(database.Pool)

	// Initialize services
	ordersService := orders.NewService(ordersRepo, database)
	jobsService := jobs.NewService(jobsRepo, cfg.Workers, cfg.BatchSize, cfg.CSVDir)

	// Initialize handlers
	ordersHandler := orders.NewHandler(ordersService)
	jobsHandler := jobs.NewHandler(jobsService)

	// Initialize router
	router := apphttp.NewRouter(database, ordersHandler, jobsHandler)
	engine := router.Setup()

	// Create HTTP server
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: engine,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %s", cfg.Port)
		log.Printf("Workers: %d, Batch Size: %d", cfg.Workers, cfg.BatchSize)
		log.Printf("CSV Directory: %s", cfg.CSVDir)
		log.Printf("Health check: http://localhost:%s/health", cfg.Port)
		log.Printf("API Documentation: http://localhost:%s/", cfg.Port)

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Give outstanding requests a deadline for completion
	ctx, cancel = context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	} else {
		log.Println("Server exited gracefully")
	}
}