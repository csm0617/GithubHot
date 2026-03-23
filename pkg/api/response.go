package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response is a generic API response wrapper
type Response[T any] struct {
	Data T     `json:"data"`
	Meta *Meta `json:"meta,omitempty"`
}

// Meta contains response metadata
type Meta struct {
	Count    int    `json:"count,omitempty"`
	Cached   bool   `json:"cached,omitempty"`
	CachedAt string `json:"cachedAt,omitempty"`
}

// ErrorResponse is the standard error response format
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail contains error information
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Success sends a successful response with data
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response[interface{}]{
		Data: data,
	})
}

// Error sends an error response
func Error(c *gin.Context, code int, errCode string, message string) {
	c.JSON(code, ErrorResponse{
		Error: ErrorDetail{
			Code:    errCode,
			Message: message,
		},
	})
}
