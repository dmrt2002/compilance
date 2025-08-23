// pkg/response/response.go
package response

import (
	"github.com/gin-gonic/gin"
)

// APIError defines the error format in the response
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// APIResponse defines the standard response structure
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}

// JSON sends a standardized success response
func JSON(c *gin.Context, status int, data interface{}) {
	c.JSON(status, APIResponse{
		Success: true,
		Data:    data,
	})
}
