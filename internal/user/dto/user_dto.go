package dto

type UserResponseDTO struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	Mobile    string `json:"mobile"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type UserCreateDTO struct {
	Name   string `json:"name" binding:"required"`
	Email  string `json:"email" binding:"required,email"`
	Mobile string `json:"mobile"`
	Status string `json:"status" binding:"required"` // you can use enum validation here if needed
}

type CreateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type AuthenticatedUser struct {
	ID string `json:"id"`
}

type UserUpdateDTO struct {
	Name   *string `json:"name,omitempty"`
	Email  *string `json:"email,omitempty" binding:"omitempty,email"` // Optional email with validation
	Mobile *string `json:"mobile,omitempty"`
	Status *string `json:"status,omitempty"` // Optional, e.g., "active", "inactive"
}
