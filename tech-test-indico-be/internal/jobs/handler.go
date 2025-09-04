package jobs

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"tech-test-recruitment/internal/shared"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// CreateSettlementJob creates a new settlement job
// POST /jobs/settlement
func (h *Handler) CreateSettlementJob(c *gin.Context) {
	var req CreateSettlementJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.ErrorResponse(c, http.StatusBadRequest, shared.ErrCodeInvalidInput, "Invalid request format")
		return
	}

	// Parse dates
	fromDate, err := time.Parse("2006-01-02", req.From)
	if err != nil {
		shared.ErrorResponse(c, http.StatusBadRequest, shared.ErrCodeInvalidInput, "Invalid from date format, expected YYYY-MM-DD")
		return
	}

	toDate, err := time.Parse("2006-01-02", req.To)
	if err != nil {
		shared.ErrorResponse(c, http.StatusBadRequest, shared.ErrCodeInvalidInput, "Invalid to date format, expected YYYY-MM-DD")
		return
	}

	// Validate date range
	if toDate.Before(fromDate) {
		shared.ErrorResponse(c, http.StatusBadRequest, shared.ErrCodeInvalidInput, "To date must be after from date")
		return
	}

	// Ensure dates are at start of day
	fromDate = time.Date(fromDate.Year(), fromDate.Month(), fromDate.Day(), 0, 0, 0, 0, time.UTC)
	toDate = time.Date(toDate.Year(), toDate.Month(), toDate.Day(), 23, 59, 59, 999999999, time.UTC)

	// Create settlement job
	job, err := h.service.CreateSettlementJob(c.Request.Context(), fromDate, toDate)
	if err != nil {
		shared.HandleError(c, err)
		return
	}

	shared.SuccessResponse(c, http.StatusCreated, gin.H{
		"job_id": job.ID,
		"status": job.Status,
		"message": "Settlement job created successfully",
	})
}

// GetJob retrieves job status and details
// GET /jobs/:id
func (h *Handler) GetJob(c *gin.Context) {
	jobIDStr := c.Param("id")
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		shared.ErrorResponse(c, http.StatusBadRequest, shared.ErrCodeInvalidInput, "Invalid job ID format")
		return
	}

	job, err := h.service.GetJobByID(c.Request.Context(), jobID)
	if err != nil {
		shared.HandleError(c, err)
		return
	}

	// Calculate progress percentage
	var progressPercent float64
	if job.Total > 0 {
		progressPercent = float64(job.Processed) / float64(job.Total) * 100
	}

	response := gin.H{
		"id":               job.ID,
		"type":             job.Type,
		"status":           job.Status,
		"from_date":        job.FromDate.Format("2006-01-02"),
		"to_date":          job.ToDate.Format("2006-01-02"),
		"total":            job.Total,
		"processed":        job.Processed,
		"progress_percent": progressPercent,
		"cancel_requested": job.CancelRequested,
		"created_at":       job.CreatedAt,
		"updated_at":       job.UpdatedAt,
	}

	// Add result path if completed
	if job.ResultPath != nil {
		response["result_path"] = *job.ResultPath
	}

	// Add error text if failed
	if job.ErrorText != nil {
		response["error_text"] = *job.ErrorText
	}

	shared.SuccessResponse(c, http.StatusOK, response)
}

// CancelJob cancels a running job
// POST /jobs/:id/cancel
func (h *Handler) CancelJob(c *gin.Context) {
	jobIDStr := c.Param("id")
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		shared.ErrorResponse(c, http.StatusBadRequest, shared.ErrCodeInvalidInput, "Invalid job ID format")
		return
	}

	err = h.service.CancelJob(c.Request.Context(), jobID)
	if err != nil {
		shared.HandleError(c, err)
		return
	}

	shared.SuccessResponse(c, http.StatusOK, gin.H{
		"message": "Job cancellation requested successfully",
	})
}

// DownloadResult downloads the CSV result file
// GET /jobs/:id/download
func (h *Handler) DownloadResult(c *gin.Context) {
	jobIDStr := c.Param("id")
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		shared.ErrorResponse(c, http.StatusBadRequest, shared.ErrCodeInvalidInput, "Invalid job ID format")
		return
	}

	job, err := h.service.GetJobByID(c.Request.Context(), jobID)
	if err != nil {
		shared.HandleError(c, err)
		return
	}

	// Check if job is completed and has result
	if job.Status != JobStatusCompleted {
		shared.ErrorResponse(c, http.StatusBadRequest, shared.ErrCodeInvalidInput, "Job is not completed yet")
		return
	}

	if job.ResultPath == nil {
		shared.ErrorResponse(c, http.StatusNotFound, shared.ErrCodeFileNotFound, "Result file not found")
		return
	}

	// Set headers for file download
	filename := "settlement_" + job.ID.String() + ".csv"
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Header("Content-Type", "application/octet-stream")

	// Serve the file
	c.File(*job.ResultPath)
}

// RegisterRoutes registers job-related routes
func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	jobs := router.Group("/jobs")
	{
		// Settlement job endpoints
		jobs.POST("/settlement", h.CreateSettlementJob)
		jobs.GET("/:id", h.GetJob)
		jobs.POST("/:id/cancel", h.CancelJob)
		jobs.GET("/:id/download", h.DownloadResult)
	}
}