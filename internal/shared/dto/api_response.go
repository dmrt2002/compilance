package shareddto

import (
	"errors"
	"net/http"
)

// Standard API response format
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

// APIError implements error
type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *APIError) Error() string {
	return e.Message
}

// Factory methods
func NewBadRequestError(message string) *APIError {
	return &APIError{Code: http.StatusBadRequest, Message: message}
}

func NewInternalError(message string) *APIError {
	return &APIError{Code: http.StatusInternalServerError, Message: message}
}

func NewNotFoundError(message string) *APIError {
	return &APIError{Code: http.StatusNotFound, Message: message}
}

func NewUnauthorizedError(message string) *APIError {
	return &APIError{Code: http.StatusUnauthorized, Message: message}
}

// Helper type checkers
func IsBadRequest(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Code == http.StatusBadRequest
}

func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Code == http.StatusNotFound
}

func IsInternal(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Code == http.StatusInternalServerError
}

func IsUnauthorized(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Code == http.StatusUnauthorized
}
