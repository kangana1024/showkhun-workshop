package repository

import (
	"context"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// UserFilter narrows a user listing. All fields are optional and applied as
// typed equality — never a raw map — to guard against NoSQL injection.
type UserFilter struct {
	Role     *model.UserRole
	IsActive *bool
}

// UserListParams bundles filtering and pagination for List.
type UserListParams struct {
	Filter UserFilter
	Limit  int64
	Offset int64
}

// UserRepository is the persistence contract for user accounts.
type UserRepository interface {
	// Create inserts a new user, populating its ID and timestamps. Returns
	// ErrConflict if the email or username is already taken.
	Create(ctx context.Context, u *model.User) error

	// GetByID fetches a user by ObjectID. Returns ErrNotFound if absent.
	GetByID(ctx context.Context, id bson.ObjectID) (*model.User, error)

	// GetByEmail fetches a user by email (the login identifier). Returns
	// ErrNotFound if absent.
	GetByEmail(ctx context.Context, email string) (*model.User, error)

	// List returns users matching params plus the total match count.
	List(ctx context.Context, params UserListParams) (users []model.User, total int64, err error)

	// Update applies the given field set to the user identified by id. Returns
	// ErrNotFound if absent and ErrConflict on a unique-constraint violation.
	Update(ctx context.Context, id bson.ObjectID, fields bson.M) (*model.User, error)

	// SetRefreshTokenHash records the hash of the user's current refresh token's
	// jti, replacing any previous value (token rotation). Returns ErrNotFound if
	// the user is absent.
	SetRefreshTokenHash(ctx context.Context, id bson.ObjectID, hash string) (*model.User, error)

	// BumpTokenVersion atomically increments the user's token_version and clears
	// the stored refresh-token hash, revoking every outstanding refresh token for
	// the account (used on disable, detected refresh-token reuse, etc.). It returns
	// the user's new token_version. Returns ErrNotFound if the user is absent.
	BumpTokenVersion(ctx context.Context, id bson.ObjectID) (int, error)

	// Delete removes a user by id. Returns ErrNotFound if absent.
	Delete(ctx context.Context, id bson.ObjectID) error

	// Count returns the total number of user documents. Used to decide whether to
	// seed an initial admin on startup.
	Count(ctx context.Context) (int64, error)
}
