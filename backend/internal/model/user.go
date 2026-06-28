package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// UserRole enumerates the access levels a user account can hold.
type UserRole string

// User role values.
const (
	UserRoleAdmin    UserRole = "admin"
	UserRoleOperator UserRole = "operator"
	UserRoleViewer   UserRole = "viewer"
)

// Valid reports whether r is a recognised user role.
func (r UserRole) Valid() bool {
	switch r {
	case UserRoleAdmin, UserRoleOperator, UserRoleViewer:
		return true
	default:
		return false
	}
}

// User is an account that can sign in to the platform.
type User struct {
	ID       bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Email    string        `bson:"email"         json:"email"`
	Username string        `bson:"username"      json:"username"`
	// PasswordHash stores a bcrypt (or similar) hash. It is never serialised to
	// API responses.
	PasswordHash string     `bson:"password_hash"          json:"-"`
	Role         UserRole   `bson:"role"                   json:"role"`
	DisplayName  string     `bson:"display_name,omitempty" json:"display_name,omitempty"`
	IsActive     bool       `bson:"is_active"              json:"is_active"`
	LastLoginAt  *time.Time `bson:"last_login_at,omitempty" json:"last_login_at,omitempty"`
	CreatedAt    time.Time  `bson:"created_at"             json:"created_at"`
	UpdatedAt    time.Time  `bson:"updated_at"             json:"updated_at"`
}

// CollectionName returns the MongoDB collection users are stored in.
func (User) CollectionName() string { return "users" }
