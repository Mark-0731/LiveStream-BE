package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"runtime"

	"github.com/gin-gonic/gin"
)

// ErrorCode represents different types of errors
type ErrorCode string

const (
	// Authentication errors
	ErrInvalidCredentials ErrorCode = "INVALID_CREDENTIALS"
	ErrTokenExpired       ErrorCode = "TOKEN_EXPIRED"
	ErrTokenInvalid       ErrorCode = "TOKEN_INVALID"
	ErrUnauthorized       ErrorCode = "UNAUTHORIZED"
	ErrForbidden          ErrorCode = "FORBIDDEN"

	// Validation errors
	ErrValidationFailed ErrorCode = "VALIDATION_FAILED"
	ErrInvalidInput     ErrorCode = "INVALID_INPUT"
	ErrMissingFields    ErrorCode = "MISSING_FIELDS"

	// Resource errors
	ErrResourceNotFound ErrorCode = "RESOURCE_NOT_FOUND"
	ErrResourceExists   ErrorCode = "RESOURCE_EXISTS"
	ErrResourceConflict ErrorCode = "RESOURCE_CONFLICT"

	// Database errors
	ErrDatabaseConnection ErrorCode = "DATABASE_CONNECTION"
	ErrDatabaseQuery      ErrorCode = "DATABASE_QUERY"

	// File upload errors
	ErrFileUpload ErrorCode = "FILE_UPLOAD_ERROR"
	ErrFileSize   ErrorCode = "FILE_SIZE_EXCEEDED"
	ErrFileType   ErrorCode = "INVALID_FILE_TYPE"

	// Server errors
	ErrInternalServer     ErrorCode = "INTERNAL_SERVER_ERROR"
	ErrServiceUnavailable ErrorCode = "SERVICE_UNAVAILABLE"
)

// APIError represents a structured API error
type APIError struct {
	Code       ErrorCode   `json:"code"`
	Message    string      `json:"message"`
	Details    interface{} `json:"details,omitempty"`
	StatusCode int         `json:"-"`
}

// Error implements the error interface
func (e *APIError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// NewAPIError creates a new API error
func NewAPIError(code ErrorCode, message string, statusCode int) *APIError {
	return &APIError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
	}
}

// NewValidationError creates a validation error with details
func NewValidationError(message string, details interface{}) *APIError {
	return &APIError{
		Code:       ErrValidationFailed,
		Message:    message,
		Details:    details,
		StatusCode: 400,
	}
}

// RespondWithAPIError sends a structured error response
func RespondWithAPIError(c *gin.Context, err *APIError) {
	response := gin.H{
		"success": false,
		"error":   err.Message,
		"code":    string(err.Code),
	}

	if err.Details != nil {
		response["details"] = err.Details
	}

	c.JSON(err.StatusCode, response)
}

// ErrorResponse represents the error response structure
type ErrorResponse struct {
	Success bool        `json:"success"`
	Error   string      `json:"error"`
	Code    string      `json:"code"`
	Details interface{} `json:"details,omitempty"`
}

// Common error constructors
func ErrInvalidCredentialsError() *APIError {
	return NewAPIError(ErrInvalidCredentials, "Invalid email or password", 401)
}

func ErrTokenExpiredError() *APIError {
	return NewAPIError(ErrTokenExpired, "Token has expired", 401)
}

func ErrUnauthorizedError() *APIError {
	return NewAPIError(ErrUnauthorized, "Authentication required", 401)
}

func ErrForbiddenError() *APIError {
	return NewAPIError(ErrForbidden, "Access denied", 403)
}

func ErrResourceNotFoundError(resource string) *APIError {
	return NewAPIError(ErrResourceNotFound, fmt.Sprintf("%s not found", resource), 404)
}

func ErrResourceExistsError(resource string) *APIError {
	return NewAPIError(ErrResourceExists, fmt.Sprintf("%s already exists", resource), 409)
}

func ErrInternalServerError() *APIError {
	return NewAPIError(ErrInternalServer, "Internal server error", 500)
}

func ErrDatabaseConnectionError() *APIError {
	return NewAPIError(ErrDatabaseConnection, "Database connection failed", 500)
}

func ErrFileUploadError(message string) *APIError {
	return NewAPIError(ErrFileUpload, message, 400)
}

// HandlePanic recovers from panics and converts them to internal server errors
func HandlePanic(c *gin.Context, recovered interface{}) {
	// Get stack trace
	buf := make([]byte, 1024)
	n := runtime.Stack(buf, false)
	stack := string(buf[:n])

	// Log panic
	log.Printf("[PANIC] %v\nStack: %s", recovered, stack)

	// Convert panic to error response
	RespondWithAPIError(c, NewAPIError(ErrInternalServer, "An unexpected error occurred", 500))
}

// GenerateRequestID creates a unique request ID for tracking
func GenerateRequestID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
