package orders

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"tech-test-recruitment/internal/shared"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// CreateOrder handles POST /orders
// Creates a new order with atomic stock decrement to prevent overselling
func (h *Handler) CreateOrder(c *gin.Context) {
	var req CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.ErrorResponse(c, http.StatusBadRequest, shared.ErrCodeInvalidInput, err.Error())
		return
	}

	order, err := h.service.CreateOrder(c.Request.Context(), &req)
	if err != nil {
		shared.HandleError(c, err)
		return
	}

	shared.SuccessResponse(c, http.StatusCreated, order)
}

// GetOrder handles GET /orders/:id
// Retrieves order details by ID
func (h *Handler) GetOrder(c *gin.Context) {
	orderIDStr := c.Param("id")
	orderID, err := strconv.ParseInt(orderIDStr, 10, 64)
	if err != nil {
		shared.ErrorResponse(c, http.StatusBadRequest, shared.ErrCodeInvalidInput, "Invalid order ID")
		return
	}

	order, err := h.service.GetOrderByID(c.Request.Context(), orderID)
	if err != nil {
		shared.HandleError(c, err)
		return
	}

	shared.SuccessResponse(c, http.StatusOK, order)
}

// GetProduct handles GET /products/:id (optional endpoint for debugging)
// Retrieves product details by ID
func (h *Handler) GetProduct(c *gin.Context) {
	productIDStr := c.Param("id")
	productID, err := strconv.ParseInt(productIDStr, 10, 64)
	if err != nil {
		shared.ErrorResponse(c, http.StatusBadRequest, shared.ErrCodeInvalidInput, "Invalid product ID")
		return
	}

	product, err := h.service.GetProductByID(c.Request.Context(), productID)
	if err != nil {
		shared.HandleError(c, err)
		return
	}

	shared.SuccessResponse(c, http.StatusOK, product)
}

// RegisterRoutes registers order-related routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	router.POST("", h.CreateOrder)
	router.GET("/:id", h.GetOrder)
	router.GET("/products/:id", h.GetProduct) // Optional for debugging
}