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
	// PasswordHash stores an argon2id PHC-encoded hash. It is never serialised to
	// API responses.
	PasswordHash string   `bson:"password_hash"          json:"-"`
	Role         UserRole `bson:"role"                   json:"role"`
	DisplayName  string   `bson:"display_name,omitempty" json:"display_name,omitempty"`
	IsActive     bool     `bson:"is_active"              json:"is_active"`
	// TokenVersion is embedded in every issued token and re-checked on refresh.
	// Bumping it (on disable, role change, password reset or detected refresh-token
	// reuse) invalidates every previously issued refresh token for this user, so an
	// admin/disable action — or a theft — can force-logout the whole token family.
	TokenVersion int `bson:"token_version"          json:"-"`
	// RefreshTokenHash is the SHA-256 (hex) of the jti of the user's CURRENT refresh
	// token. On refresh the presented token's jti must hash to this value; if it does
	// not (an already-rotated token was replayed) the token is treated as stolen and
	// the family is revoked by bumping TokenVersion. Never serialised.
	RefreshTokenHash string     `bson:"refresh_token_hash,omitempty" json:"-"`
	LastLoginAt      *time.Time `bson:"last_login_at,omitempty"      json:"last_login_at,omitempty"`
	CreatedAt        time.Time  `bson:"created_at"                   json:"created_at"`
	UpdatedAt        time.Time  `bson:"updated_at"                   json:"updated_at"`
}

// CollectionName returns the MongoDB collection users are stored in.
func (User) CollectionName() string { return "users" }
