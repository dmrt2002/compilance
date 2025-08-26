package validation

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/ZethicTech/micro-influencer-manager/pkg/response"
)

func ValidateRequest[T any](v *Validator) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req T

		// Bind JSON to struct (this will consume the body)
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, "INVALID_REQUEST", fmt.Sprintf("Bind error: %v", err))
			c.Abort()
			return
		}

		// Validate struct
		if err := v.Validate(&req); err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			c.Abort()
			return
		}

		// Save validated request in context
		c.Set("validatedBody", req)
		c.Next()
	}
}
