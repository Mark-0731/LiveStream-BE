package utils

import (
	"github.com/gin-gonic/gin"
)

// SuccessResponse represents a successful API response
type SuccessResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// PaginatedResponse represents a paginated API response
type PaginatedResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
	Meta    Meta   `json:"meta"`
}

// Meta represents pagination metadata
type Meta struct {
	Total       int64 `json:"total"`
	Page        int   `json:"page"`
	Limit       int   `json:"limit"`
	TotalPages  int   `json:"total_pages"`
	HasNext     bool  `json:"has_next"`
	HasPrevious bool  `json:"has_previous"`
}

// RespondWithSuccess sends a successful response
func RespondWithSuccess(c *gin.Context, statusCode int, message string, data any) {
	c.JSON(statusCode, gin.H{
		"success": true,
		"message": message,
		"data":    data,
	})
}

// RespondWithPaginatedSuccess sends a successful paginated response
func RespondWithPaginatedSuccess(c *gin.Context, statusCode int, message string, data any, meta Meta) {
	c.JSON(statusCode, gin.H{
		"success": true,
		"message": message,
		"data":    data,
		"meta":    meta,
	})
}

// RespondWithValidationError sends a validation error response with field details
func RespondWithValidationError(c *gin.Context, message string, fieldErrors map[string]string) {
	c.JSON(400, gin.H{
		"success":      false,
		"error":        message,
		"code":         "VALIDATION_ERROR",
		"field_errors": fieldErrors,
	})
}

// CalculatePagination calculates pagination metadata
func CalculatePagination(total int64, page, limit int) Meta {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))
	if totalPages < 1 {
		totalPages = 1
	}

	return Meta{
		Total:       total,
		Page:        page,
		Limit:       limit,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}
}

// RespondWithHealthCheck sends a health check response
func RespondWithHealthCheck(c *gin.Context, healthy bool, details map[string]any) {
	statusCode := 200
	message := "Service is healthy"

	if !healthy {
		statusCode = 503
		message = "Service is unhealthy"
	}

	c.JSON(statusCode, gin.H{
		"success": healthy,
		"message": message,
		"data": gin.H{
			"status":  gin.H{"healthy": healthy},
			"details": details,
		},
	})
}
