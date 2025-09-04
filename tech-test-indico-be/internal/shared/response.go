package shared

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIResponse represents a standard API response
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

// ErrorInfo represents error information in API response
type ErrorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// SuccessResponse sends a successful response
func SuccessResponse(c *gin.Context, statusCode int, data interface{}) {
	c.JSON(statusCode, APIResponse{
		Success: true,
		Data:    data,
	})
}

// ErrorResponse sends an error response
func ErrorResponse(c *gin.Context, statusCode int, code, message string) {
	c.JSON(statusCode, APIResponse{
		Success: false,
		Error: &ErrorInfo{
			Code:    code,
			Message: message,
		},
	})
}

// HandleError handles application errors and sends appropriate response
func HandleError(c *gin.Context, err error) {
	if appErr := GetAppError(err); appErr != nil {
		statusCode := getStatusCodeFromError(appErr.Code)
		ErrorResponse(c, statusCode, appErr.Code, appErr.Message)
		return
	}

	// Unknown error
	ErrorResponse(c, http.StatusInternalServerError, ErrCodeInternalError, "Internal server error")
}

// getStatusCodeFromError maps error codes to HTTP status codes
func getStatusCodeFromError(code string) int {
	switch code {
	case ErrCodeOutOfStock:
		return http.StatusConflict
	case ErrCodeNotFound, ErrCodeJobNotFound, ErrCodeFileNotFound:
		return http.StatusNotFound
	case ErrCodeInvalidInput:
		return http.StatusBadRequest
	case ErrCodeJobCancelled:
		return http.StatusGone
	default:
		return http.StatusInternalServerError
	}
}

// HealthResponse represents health check response
type HealthResponse struct {
	Status string `json:"status"`
	Time   string `json:"time"`
}

// JobResponse represents job creation response
type JobResponse struct {
	JobID  string `json:"job_id"`
	Status string `json:"status"`
}

// JobStatusResponse represents job status response
type JobStatusResponse struct {
	JobID       string  `json:"job_id"`
	Status      string  `json:"status"`
	Progress    float64 `json:"progress,omitempty"`
	Processed   int64   `json:"processed,omitempty"`
	Total       int64   `json:"total,omitempty"`
	DownloadURL string  `json:"download_url,omitempty"`
	Error       string  `json:"error,omitempty"`
}