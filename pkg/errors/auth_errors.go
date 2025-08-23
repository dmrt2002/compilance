package errors

import "fmt"

// AppError is a custom error type for the application
type AppError struct {
	Code    string
	Message string
	Err     error
}

// Error returns the string representation of the AppError
func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// NewAppError creates a new AppError
func NewAppError(code, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// #nosec G101 -- this is just an error code, not a credential
const (
	CodeInvalidCredentials = "AUTH_INVALID"
	CodeUserNotFound       = "AUTH_USER_NOT_FOUND"
)

// Helper functions for creating common auth errors

func ErrInvalidCredentials() *AppError {
	return NewAppError(CodeInvalidCredentials, "Invalid email or password", nil)
}

func ErrUserNotFound() *AppError {
	return NewAppError(CodeUserNotFound, "User not found", nil)
}
