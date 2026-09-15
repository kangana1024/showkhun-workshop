package service

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/auth"
	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// AuthService implements user authentication and account management on top of a
// UserRepository, an argon2id Hasher and a JWT TokenManager. All credential
// checks are funnelled through here so the security-sensitive logic (generic
// errors, throttling, role assignment) lives in one place.
type AuthService struct {
	repo     repository.UserRepository
	hasher   *auth.Hasher
	tokens   *auth.TokenManager
	throttle *loginThrottle
	now      func() time.Time
}

// AuthDeps bundles the collaborators an AuthService needs.
type AuthDeps struct {
	Repo   repository.UserRepository
	Hasher *auth.Hasher
	Tokens *auth.TokenManager
}

// LoginThrottleConfig configures the per-account login lockout.
type LoginThrottleConfig struct {
	MaxAttempts int
	Window      time.Duration
	Lockout     time.Duration
}

// NewAuthService constructs an AuthService.
func NewAuthService(deps AuthDeps, throttle LoginThrottleConfig) *AuthService {
	return &AuthService{
		repo:     deps.Repo,
		hasher:   deps.Hasher,
		tokens:   deps.Tokens,
		throttle: newLoginThrottle(throttle.MaxAttempts, throttle.Window, throttle.Lockout),
		now:      time.Now,
	}
}

// Register creates a self-service account. Self-registration always yields the
// lowest-privilege role (viewer): a client can never assign itself a higher role
// — only an admin can, via CreateUser.
func (s *AuthService) Register(ctx context.Context, req model.RegisterRequest) (*model.User, error) {
	return s.createUser(ctx, createUserInput{
		Email:       req.Email,
		Username:    req.Username,
		Password:    req.Password,
		Role:        model.UserRoleViewer,
		DisplayName: req.DisplayName,
	})
}

// Login verifies an email/password pair and, on success, issues an access +
// refresh token pair. Failures return a single generic ErrUnauthorized
// regardless of cause (unknown user, wrong password, inactive account) so the
// endpoint cannot be used to enumerate accounts. Repeated failures for the same
// account arm a temporary lockout (ErrLockedOut).
func (s *AuthService) Login(ctx context.Context, req model.LoginRequest) (*model.User, auth.IssuedTokens, error) {
	key := throttleKey(req.Email)
	if !s.throttle.allowed(key) {
		return nil, auth.IssuedTokens{}, ErrLockedOut
	}

	user, err := s.repo.GetByEmail(ctx, normalizeEmail(req.Email))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			// Still run a hash verification against a dummy value so the response
			// time for an unknown account matches that of a known one (defends
			// against timing-based user enumeration), then record the failure.
			_, _ = s.hasher.Verify(req.Password, dummyHash)
			s.throttle.recordFailure(key)
			return nil, auth.IssuedTokens{}, ErrUnauthorized
		}
		return nil, auth.IssuedTokens{}, err
	}

	ok, err := s.hasher.Verify(req.Password, user.PasswordHash)
	if err != nil || !ok || !user.IsActive {
		s.throttle.recordFailure(key)
		return nil, auth.IssuedTokens{}, ErrUnauthorized
	}

	s.throttle.recordSuccess(key)

	tokens, err := s.issueAndStore(ctx, user)
	if err != nil {
		return nil, auth.IssuedTokens{}, err
	}

	// Best-effort last-login stamp; a failure here must not fail the login. Re-read
	// the user afterwards so the returned doc reflects both the new refresh-token
	// hash (set by issueAndStore) and the timestamp.
	now := s.now().UTC()
	if updated, uerr := s.repo.Update(ctx, user.ID, bson.M{"last_login_at": now}); uerr == nil {
		user = updated
	}

	return user, tokens, nil
}

// issueAndStore mints a token pair for user and persists the hash of the new
// refresh token's jti as the user's current (rotation) token. The returned user
// pointer's RefreshTokenHash is updated in place to match.
func (s *AuthService) issueAndStore(ctx context.Context, user *model.User) (auth.IssuedTokens, error) {
	tokens, err := s.tokens.Issue(user)
	if err != nil {
		return auth.IssuedTokens{}, err
	}
	hash := hashJTI(tokens.RefreshJTI)
	if _, err := s.repo.SetRefreshTokenHash(ctx, user.ID, hash); err != nil {
		return auth.IssuedTokens{}, err
	}
	user.RefreshTokenHash = hash
	return tokens, nil
}

// Refresh exchanges a valid refresh token for a fresh access + refresh pair,
// rotating the refresh token and detecting reuse. The user's current role is
// re-read from the database so a role change (or deactivation) takes effect on
// the next refresh rather than lingering for the life of a long-lived token.
//
// Security model:
//   - The token's `ver` claim must equal the user's current TokenVersion. An
//     admin disable, role/password change or a detected theft bumps TokenVersion,
//     instantly invalidating every previously issued refresh token (forced logout).
//   - The token is rotated: the presented token's jti must hash to the user's
//     stored RefreshTokenHash (i.e. it is the CURRENT refresh token). On success a
//     brand-new refresh token is issued and stored, retiring the old one.
//   - Reuse detection: if a syntactically valid, in-version refresh token is
//     presented whose jti does NOT match the stored hash, it is an already-rotated
//     (consumed) token being replayed — treated as theft. The whole family is
//     revoked by bumping TokenVersion, so neither the attacker's nor the victim's
//     outstanding tokens work; both must re-authenticate.
func (s *AuthService) Refresh(ctx context.Context, req model.RefreshRequest) (*model.User, auth.IssuedTokens, error) {
	claims, err := s.tokens.Verify(req.RefreshToken, auth.RefreshToken)
	if err != nil {
		return nil, auth.IssuedTokens{}, ErrUnauthorized
	}
	oid, err := bson.ObjectIDFromHex(claims.Subject)
	if err != nil {
		return nil, auth.IssuedTokens{}, ErrUnauthorized
	}
	user, err := s.repo.GetByID(ctx, oid)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, auth.IssuedTokens{}, ErrUnauthorized
		}
		return nil, auth.IssuedTokens{}, err
	}
	if !user.IsActive {
		return nil, auth.IssuedTokens{}, ErrUnauthorized
	}

	// Token version gate: a stale version means the family was revoked (disable,
	// role/password change, or a prior theft detection). Reject without rotating.
	if claims.Ver != user.TokenVersion {
		return nil, auth.IssuedTokens{}, ErrUnauthorized
	}

	// Rotation + reuse detection. Compare the presented jti's hash against the
	// stored current-token hash in constant time. A mismatch on an otherwise valid,
	// in-version token means a consumed token is being replayed — revoke the family.
	presented := hashJTI(claims.ID)
	if user.RefreshTokenHash == "" || !constantTimeEqual(presented, user.RefreshTokenHash) {
		// Treat as theft: bump the version so every outstanding token (the attacker's
		// and the legitimate user's) is invalidated. Best-effort; either way the
		// refresh is refused.
		_, _ = s.repo.BumpTokenVersion(ctx, oid)
		return nil, auth.IssuedTokens{}, ErrUnauthorized
	}

	tokens, err := s.issueAndStore(ctx, user)
	if err != nil {
		return nil, auth.IssuedTokens{}, err
	}
	return user, tokens, nil
}

// GetByID returns the user with the given id, used to resolve the principal
// behind an access token (e.g. for the /me endpoint).
func (s *AuthService) GetByID(ctx context.Context, id string) (*model.User, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("%w: id is not a valid id", ErrInvalidInput)
	}
	user, err := s.repo.GetByID(ctx, oid)
	if err != nil {
		return nil, mapRepoError(err)
	}
	return user, nil
}

// --- Admin user management -------------------------------------------------

// CreateUser provisions an account with an explicit role. Admin-only at the
// transport layer (enforced by RBAC middleware).
func (s *AuthService) CreateUser(ctx context.Context, req model.CreateUserRequest) (*model.User, error) {
	if !req.Role.Valid() {
		return nil, fmt.Errorf("%w: invalid role", ErrInvalidInput)
	}
	return s.createUser(ctx, createUserInput{
		Email:       req.Email,
		Username:    req.Username,
		Password:    req.Password,
		Role:        req.Role,
		DisplayName: req.DisplayName,
	})
}

// ListUsers returns a page of users plus the total count.
func (s *AuthService) ListUsers(ctx context.Context, p repository.UserListParams) ([]model.User, int64, error) {
	users, total, err := s.repo.List(ctx, p)
	if err != nil {
		return nil, 0, mapRepoError(err)
	}
	return users, total, nil
}

// UpdateUser applies an admin edit. A new password is re-hashed; the plaintext
// is never persisted. Changes that affect a session's trust — role, active state
// or password — also bump the user's token_version, so any outstanding refresh
// tokens are revoked and the change cannot be circumvented by an old token. The
// actorID (the admin performing the edit) is used to prevent an admin from
// stripping their own admin role or deactivating themselves, which would risk
// locking the platform out of administration.
func (s *AuthService) UpdateUser(ctx context.Context, actorID, id string, req model.UpdateUserRequest) (*model.User, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("%w: id is not a valid id", ErrInvalidInput)
	}

	// Self-protection: an admin must not demote or deactivate their own account.
	// Without this guard the last admin could accidentally lock everyone out.
	if actorID == id {
		if req.Role != nil && *req.Role != model.UserRoleAdmin {
			return nil, fmt.Errorf("%w: you cannot remove your own admin role", ErrInvalidInput)
		}
		if req.IsActive != nil && !*req.IsActive {
			return nil, fmt.Errorf("%w: you cannot deactivate your own account", ErrInvalidInput)
		}
	}

	fields := bson.M{}
	revokeSessions := false
	if req.Role != nil {
		if !req.Role.Valid() {
			return nil, fmt.Errorf("%w: invalid role", ErrInvalidInput)
		}
		fields["role"] = *req.Role
		revokeSessions = true
	}
	if req.DisplayName != nil {
		fields["display_name"] = *req.DisplayName
	}
	if req.IsActive != nil {
		fields["is_active"] = *req.IsActive
		revokeSessions = true
	}
	if req.Password != nil {
		hash, herr := s.hasher.Hash(*req.Password)
		if herr != nil {
			return nil, herr
		}
		fields["password_hash"] = hash
		revokeSessions = true
	}

	user, err := s.repo.Update(ctx, oid, fields)
	if err != nil {
		return nil, mapRepoError(err)
	}

	// Revoke outstanding sessions after a trust-affecting change. The new
	// token_version is reflected on the returned user.
	if revokeSessions {
		if ver, berr := s.repo.BumpTokenVersion(ctx, oid); berr == nil {
			user.TokenVersion = ver
			user.RefreshTokenHash = ""
		}
	}
	return user, nil
}

// DeleteUser removes an account.
func (s *AuthService) DeleteUser(ctx context.Context, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("%w: id is not a valid id", ErrInvalidInput)
	}
	if err := s.repo.Delete(ctx, oid); err != nil {
		return mapRepoError(err)
	}
	return nil
}

// SeedAdmin provisions an initial admin account when the users collection is
// empty. It is a no-op once any user exists, so it is safe to call on every
// startup. Returns true if an admin was created.
func (s *AuthService) SeedAdmin(ctx context.Context, email, username, password string) (bool, error) {
	count, err := s.repo.Count(ctx)
	if err != nil {
		return false, mapRepoError(err)
	}
	if count > 0 {
		return false, nil
	}
	if _, err := s.createUser(ctx, createUserInput{
		Email:       email,
		Username:    username,
		Password:    password,
		Role:        model.UserRoleAdmin,
		DisplayName: "Administrator",
	}); err != nil {
		return false, err
	}
	return true, nil
}

// --- internals -------------------------------------------------------------

type createUserInput struct {
	Email       string
	Username    string
	Password    string
	Role        model.UserRole
	DisplayName string
}

func (s *AuthService) createUser(ctx context.Context, in createUserInput) (*model.User, error) {
	hash, err := s.hasher.Hash(in.Password)
	if err != nil {
		return nil, err
	}
	user := &model.User{
		Email:        normalizeEmail(in.Email),
		Username:     strings.TrimSpace(in.Username),
		PasswordHash: hash,
		Role:         in.Role,
		DisplayName:  strings.TrimSpace(in.DisplayName),
		IsActive:     true,
	}
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, mapRepoError(err)
	}
	return user, nil
}

// normalizeEmail lower-cases and trims the email so lookups and the unique index
// are case-insensitive on the local conventions we accept.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// throttleKey derives the lockout key from the login identifier.
func throttleKey(email string) string {
	return normalizeEmail(email)
}

// hashJTI returns the SHA-256 hex digest of a refresh token's jti. Only the hash
// is persisted, so a database read cannot reconstruct a usable refresh token.
func hashJTI(jti string) string {
	sum := sha256.Sum256([]byte(jti))
	return hex.EncodeToString(sum[:])
}

// constantTimeEqual compares two equal-length hex digests without leaking timing
// information about how far they match.
func constantTimeEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// dummyHash is a precomputed argon2id hash of a random value. Verifying against
// it for unknown accounts equalises the login response time so an attacker
// cannot distinguish "no such user" from "wrong password" by timing.
const dummyHash = "$argon2id$v=19$m=65536,t=3,p=2$JVPZCDArRt5XH4rZ7+r9Tg$0VD8OrxpbjAQ9Efq2wq7Ppa6yFIf/pQeItxXikl9FZc"
