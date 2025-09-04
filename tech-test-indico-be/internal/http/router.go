package http

import (
	"net/http"
	"time"

	"tech-test-recruitment/internal/db"
	"tech-test-recruitment/internal/jobs"
	"tech-test-recruitment/internal/orders"
	"tech-test-recruitment/internal/shared"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Router struct {
	engine        *gin.Engine
	db            *db.DB
	ordersHandler *orders.Handler
	jobsHandler   *jobs.Handler
}

func NewRouter(database *db.DB, ordersHandler *orders.Handler, jobsHandler *jobs.Handler) *Router {
	return &Router{
		db:            database,
		ordersHandler: ordersHandler,
		jobsHandler:   jobsHandler,
	}
}

func (r *Router) Setup() *gin.Engine {
	r.engine = gin.New()

	// Add middleware
	r.setupMiddleware()

	// Setup routes
	r.setupRoutes()

	return r.engine
}

func (r *Router) setupMiddleware() {
	// Recovery middleware
	r.engine.Use(gin.Recovery())

	// Logger middleware
	r.engine.Use(gin.Logger())

	// CORS middleware
	r.engine.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Custom error handling middleware
	r.engine.Use(r.errorHandlingMiddleware())
}

func (r *Router) setupRoutes() {
	// Health check endpoint
	r.engine.GET("/health", r.healthCheck)

	// API v1 routes
	v1 := r.engine.Group("/api/v1")
	{
		// Register orders routes
		orders := v1.Group("/orders")
		r.ordersHandler.RegisterRoutes(orders)

		// Register jobs routes
		r.jobsHandler.RegisterRoutes(v1)
	}

	// Root endpoint
	r.engine.GET("/", func(c *gin.Context) {
		shared.SuccessResponse(c, http.StatusOK, gin.H{
			"message": "Tech Test Recruitment API",
			"version": "1.0.0",
			"endpoints": gin.H{
				"health":     "/health",
				"orders":     "/api/v1/orders",
				"products":   "/api/v1/products",
				"jobs":       "/api/v1/jobs",
				"settlement": "/api/v1/jobs/settlement",
			},
		})
	})

	// 404 handler
	r.engine.NoRoute(func(c *gin.Context) {
		shared.ErrorResponse(c, http.StatusNotFound, shared.ErrCodeNotFound, "Endpoint not found")
	})
}

// healthCheck handles health check requests
func (r *Router) healthCheck(c *gin.Context) {
	// Check database health
	ctx := c.Request.Context()
	err := r.db.HealthCheck(ctx)
	if err != nil {
		shared.ErrorResponse(c, http.StatusInternalServerError, shared.ErrCodeInternalError, "Database connection failed")
		return
	}

	shared.SuccessResponse(c, http.StatusOK, gin.H{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}

// errorHandlingMiddleware handles panics and errors
func (r *Router) errorHandlingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Log the panic
				gin.DefaultErrorWriter.Write([]byte("Panic recovered: " + err.(string) + "\n"))

				// Return internal server error
				shared.ErrorResponse(c, http.StatusInternalServerError, shared.ErrCodeInternalError, "Internal server error")
				c.Abort()
			}
		}()

		c.Next()
	}
}

// GetEngine returns the gin engine
func (r *Router) GetEngine() *gin.Engine {
	return r.engine
}