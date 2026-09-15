package model

// RegisterRequest is the payload for self-registration. Validation tags are
// consumed by the shared validator. A registered user defaults to the lowest
// privilege (viewer); only an admin can grant higher roles via the user-admin
// endpoints, so the client cannot self-assign a role here.
type RegisterRequest struct {
	Email       string `json:"email"        validate:"required,email,max=320"`
	Username    string `json:"username"     validate:"required,min=3,max=64,alphanumdash"`
	Password    string `json:"password"     validate:"required,min=12,max=128"`
	DisplayName string `json:"display_name" validate:"omitempty,max=200"`
}

// LoginRequest is the payload for password login.
type LoginRequest struct {
	Email    string `json:"email"    validate:"required,email,max=320"`
	Password string `json:"password" validate:"required,min=1,max=128"`
}

// RefreshRequest carries a refresh token to be exchanged for a new access token.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// CreateUserRequest is the admin-only payload for provisioning an account with
// an explicit role.
type CreateUserRequest struct {
	Email       string   `json:"email"        validate:"required,email,max=320"`
	Username    string   `json:"username"     validate:"required,min=3,max=64,alphanumdash"`
	Password    string   `json:"password"     validate:"required,min=12,max=128"`
	Role        UserRole `json:"role"         validate:"required,oneof=admin operator viewer"`
	DisplayName string   `json:"display_name" validate:"omitempty,max=200"`
}

// UpdateUserRequest is the admin-only payload for editing an account. All fields
// are optional; only those present are applied.
type UpdateUserRequest struct {
	Role        *UserRole `json:"role"         validate:"omitempty,oneof=admin operator viewer"`
	DisplayName *string   `json:"display_name" validate:"omitempty,max=200"`
	IsActive    *bool     `json:"is_active"`
	Password    *string   `json:"password"     validate:"omitempty,min=12,max=128"`
}
