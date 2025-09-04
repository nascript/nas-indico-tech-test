package shared

import (
	"errors"
	"fmt"
)

// Error codes
const (
	ErrCodeOutOfStock     = "OUT_OF_STOCK"
	ErrCodeNotFound       = "NOT_FOUND"
	ErrCodeInvalidInput   = "INVALID_INPUT"
	ErrCodeInternalError  = "INTERNAL_ERROR"
	ErrCodeJobNotFound    = "JOB_NOT_FOUND"
	ErrCodeJobCancelled   = "JOB_CANCELLED"
	ErrCodeFileNotFound   = "FILE_NOT_FOUND"
)

// AppError represents application-specific errors
type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// Predefined errors
var (
	ErrOutOfStock = &AppError{
		Code:    ErrCodeOutOfStock,
		Message: "Insufficient stock",
	}

	ErrNotFound = &AppError{
		Code:    ErrCodeNotFound,
		Message: "Resource not found",
	}

	ErrJobNotFound = &AppError{
		Code:    ErrCodeJobNotFound,
		Message: "Job not found",
	}

	ErrJobCancelled = &AppError{
		Code:    ErrCodeJobCancelled,
		Message: "Job was cancelled",
	}

	ErrFileNotFound = &AppError{
		Code:    ErrCodeFileNotFound,
		Message: "File not found",
	}
)

// NewAppError creates a new application error
func NewAppError(code, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// NewInvalidInputError creates an invalid input error
func NewInvalidInputError(message string) *AppError {
	return &AppError{
		Code:    ErrCodeInvalidInput,
		Message: message,
	}
}

// NewInternalError creates an internal error
func NewInternalError(err error) *AppError {
	return &AppError{
		Code:    ErrCodeInternalError,
		Message: "Internal server error",
		Err:     err,
	}
}

// IsAppError checks if error is an AppError
func IsAppError(err error) bool {
	var appErr *AppError
	return errors.As(err, &appErr)
}

// GetAppError extracts AppError from error
func GetAppError(err error) *AppError {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return nil
}