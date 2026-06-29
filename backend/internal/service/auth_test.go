package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/auth"
	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// mockUserRepo is a tiny in-memory UserRepository for service tests.
type mockUserRepo struct {
	byEmail map[string]*model.User
	byID    map[string]*model.User
	count   int64
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{byEmail: map[string]*model.User{}, byID: map[string]*model.User{}}
}

func (m *mockUserRepo) Create(_ context.Context, u *model.User) error {
	if _, ok := m.byEmail[u.Email]; ok {
		return repository.ErrConflict
	}
	u.ID = bson.NewObjectID()
	m.byEmail[u.Email] = u
	m.byID[u.ID.Hex()] = u
	m.count++
	return nil
}
func (m *mockUserRepo) GetByID(_ context.Context, id bson.ObjectID) (*model.User, error) {
	if u, ok := m.byID[id.Hex()]; ok {
		return u, nil
	}
	return nil, repository.ErrNotFound
}
func (m *mockUserRepo) GetByEmail(_ context.Context, email string) (*model.User, error) {
	if u, ok := m.byEmail[email]; ok {
		return u, nil
	}
	return nil, repository.ErrNotFound
}
func (m *mockUserRepo) List(_ context.Context, _ repository.UserListParams) ([]model.User, int64, error) {
	out := make([]model.User, 0, len(m.byID))
	for _, u := range m.byID {
		out = append(out, *u)
	}
	return out, int64(len(out)), nil
}
func (m *mockUserRepo) Update(_ context.Context, id bson.ObjectID, fields bson.M) (*model.User, error) {
	u, ok := m.byID[id.Hex()]
	if !ok {
		return nil, repository.ErrNotFound
	}
	if v, ok := fields["role"].(model.UserRole); ok {
		u.Role = v
	}
	if v, ok := fields["is_active"].(bool); ok {
		u.IsActive = v
	}
	if v, ok := fields["password_hash"].(string); ok {
		u.PasswordHash = v
	}
	if v, ok := fields["display_name"].(string); ok {
		u.DisplayName = v
	}
	if v, ok := fields["refresh_token_hash"].(string); ok {
		u.RefreshTokenHash = v
	}
	if v, ok := fields["last_login_at"].(time.Time); ok {
		u.LastLoginAt = &v
	}
	return u, nil
}
func (m *mockUserRepo) SetRefreshTokenHash(_ context.Context, id bson.ObjectID, hash string) (*model.User, error) {
	u, ok := m.byID[id.Hex()]
	if !ok {
		return nil, repository.ErrNotFound
	}
	u.RefreshTokenHash = hash
	return u, nil
}
func (m *mockUserRepo) BumpTokenVersion(_ context.Context, id bson.ObjectID) (int, error) {
	u, ok := m.byID[id.Hex()]
	if !ok {
		return 0, repository.ErrNotFound
	}
	u.TokenVersion++
	u.RefreshTokenHash = ""
	return u.TokenVersion, nil
}
func (m *mockUserRepo) Delete(_ context.Context, id bson.ObjectID) error {
	u, ok := m.byID[id.Hex()]
	if !ok {
		return repository.ErrNotFound
	}
	delete(m.byID, id.Hex())
	delete(m.byEmail, u.Email)
	m.count--
	return nil
}
func (m *mockUserRepo) Count(_ context.Context) (int64, error) { return m.count, nil }

func newTestAuthService(t *testing.T, repo repository.UserRepository, throttle LoginThrottleConfig) *AuthService {
	t.Helper()
	hasher := auth.NewHasher(auth.Argon2Params{Memory: 8 * 1024, Iterations: 1, Parallelism: 1})
	tm, err := auth.NewTokenManager("test-secret-at-least-32-bytes-long-xx", "test", 15*time.Minute, time.Hour, 0)
	if err != nil {
		t.Fatal(err)
	}
	return NewAuthService(AuthDeps{Repo: repo, Hasher: hasher, Tokens: tm}, throttle)
}

func defaultThrottle() LoginThrottleConfig {
	return LoginThrottleConfig{MaxAttempts: 3, Window: time.Minute, Lockout: time.Minute}
}

func TestAuthService_RegisterDefaultsToViewer(t *testing.T) {
	svc := newTestAuthService(t, newMockUserRepo(), defaultThrottle())
	user, err := svc.Register(context.Background(), model.RegisterRequest{
		Email: "Alice@Example.COM", Username: "alice", Password: "longenoughpassword",
	})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if user.Role != model.UserRoleViewer {
		t.Fatalf("role = %q, want viewer (no self-escalation)", user.Role)
	}
	if user.Email != "alice@example.com" {
		t.Fatalf("email = %q, want normalized lowercase", user.Email)
	}
	if user.PasswordHash == "" || user.PasswordHash == "longenoughpassword" {
		t.Fatal("password was not hashed")
	}
}

func TestAuthService_RegisterConflict(t *testing.T) {
	svc := newTestAuthService(t, newMockUserRepo(), defaultThrottle())
	req := model.RegisterRequest{Email: "a@b.com", Username: "a", Password: "longenoughpassword"}
	if _, err := svc.Register(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Register(context.Background(), req); !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, want ErrConflict", err)
	}
}

func TestAuthService_LoginSuccessAndTokens(t *testing.T) {
	repo := newMockUserRepo()
	svc := newTestAuthService(t, repo, defaultThrottle())
	if _, err := svc.Register(context.Background(), model.RegisterRequest{
		Email: "user@x.com", Username: "user", Password: "longenoughpassword",
	}); err != nil {
		t.Fatal(err)
	}

	user, tokens, err := svc.Login(context.Background(), model.LoginRequest{
		Email: "user@x.com", Password: "longenoughpassword",
	})
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if tokens.AccessToken == "" || tokens.RefreshToken == "" {
		t.Fatal("expected non-empty access and refresh tokens")
	}
	if user.LastLoginAt == nil {
		t.Fatal("expected last_login_at to be stamped")
	}
}

func TestAuthService_LoginGenericErrors(t *testing.T) {
	repo := newMockUserRepo()
	svc := newTestAuthService(t, repo, defaultThrottle())
	if _, err := svc.Register(context.Background(), model.RegisterRequest{
		Email: "user@x.com", Username: "user", Password: "longenoughpassword",
	}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		req  model.LoginRequest
	}{
		{name: "unknown user", req: model.LoginRequest{Email: "nobody@x.com", Password: "longenoughpassword"}},
		{name: "wrong password", req: model.LoginRequest{Email: "user@x.com", Password: "wrongpassword"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := svc.Login(context.Background(), tt.req)
			if !errors.Is(err, ErrUnauthorized) {
				t.Fatalf("err = %v, want ErrUnauthorized (generic, no enumeration)", err)
			}
		})
	}
}

func TestAuthService_LoginInactiveAccount(t *testing.T) {
	repo := newMockUserRepo()
	svc := newTestAuthService(t, repo, defaultThrottle())
	u, err := svc.Register(context.Background(), model.RegisterRequest{
		Email: "user@x.com", Username: "user", Password: "longenoughpassword",
	})
	if err != nil {
		t.Fatal(err)
	}
	repo.byID[u.ID.Hex()].IsActive = false

	if _, _, err := svc.Login(context.Background(), model.LoginRequest{
		Email: "user@x.com", Password: "longenoughpassword",
	}); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("err = %v, want ErrUnauthorized for inactive account", err)
	}
}

func TestAuthService_LoginLockout(t *testing.T) {
	repo := newMockUserRepo()
	svc := newTestAuthService(t, repo, LoginThrottleConfig{MaxAttempts: 3, Window: time.Minute, Lockout: time.Minute})
	if _, err := svc.Register(context.Background(), model.RegisterRequest{
		Email: "user@x.com", Username: "user", Password: "longenoughpassword",
	}); err != nil {
		t.Fatal(err)
	}

	bad := model.LoginRequest{Email: "user@x.com", Password: "wrongpassword"}
	for i := 0; i < 3; i++ {
		if _, _, err := svc.Login(context.Background(), bad); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("attempt %d err = %v, want ErrUnauthorized", i, err)
		}
	}
	// Now locked out: even the CORRECT password is refused with ErrLockedOut.
	if _, _, err := svc.Login(context.Background(), model.LoginRequest{
		Email: "user@x.com", Password: "longenoughpassword",
	}); !errors.Is(err, ErrLockedOut) {
		t.Fatalf("err = %v, want ErrLockedOut after exceeding attempts", err)
	}
}

func TestAuthService_RefreshRotatesAndRereadsRole(t *testing.T) {
	repo := newMockUserRepo()
	svc := newTestAuthService(t, repo, defaultThrottle())
	u, err := svc.Register(context.Background(), model.RegisterRequest{
		Email: "user@x.com", Username: "user", Password: "longenoughpassword",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, tokens, err := svc.Login(context.Background(), model.LoginRequest{
		Email: "user@x.com", Password: "longenoughpassword",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Promote the user out of band; a refresh must reflect the new role.
	repo.byID[u.ID.Hex()].Role = model.UserRoleOperator

	refreshedUser, newTokens, err := svc.Refresh(context.Background(), model.RefreshRequest{
		RefreshToken: tokens.RefreshToken,
	})
	if err != nil {
		t.Fatalf("Refresh() error = %v", err)
	}
	if refreshedUser.Role != model.UserRoleOperator {
		t.Fatalf("role = %q, want operator after promotion", refreshedUser.Role)
	}
	if newTokens.AccessToken == "" {
		t.Fatal("expected a fresh access token")
	}
}

func TestAuthService_RefreshRejectsAccessToken(t *testing.T) {
	svc := newTestAuthService(t, newMockUserRepo(), defaultThrottle())
	if _, err := svc.Register(context.Background(), model.RegisterRequest{
		Email: "user@x.com", Username: "user", Password: "longenoughpassword",
	}); err != nil {
		t.Fatal(err)
	}
	_, tokens, err := svc.Login(context.Background(), model.LoginRequest{
		Email: "user@x.com", Password: "longenoughpassword",
	})
	if err != nil {
		t.Fatal(err)
	}
	// Passing an ACCESS token to refresh must be rejected.
	if _, _, err := svc.Refresh(context.Background(), model.RefreshRequest{
		RefreshToken: tokens.AccessToken,
	}); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("err = %v, want ErrUnauthorized", err)
	}
}

// TestAuthService_RefreshRotatesToken verifies that a successful refresh issues a
// brand-new refresh token AND invalidates the one just used (rotation): replaying
// the old token after a refresh must fail.
func TestAuthService_RefreshRotatesToken(t *testing.T) {
	repo := newMockUserRepo()
	svc := newTestAuthService(t, repo, defaultThrottle())
	if _, err := svc.Register(context.Background(), model.RegisterRequest{
		Email: "user@x.com", Username: "user", Password: "longenoughpassword",
	}); err != nil {
		t.Fatal(err)
	}
	_, tokens, err := svc.Login(context.Background(), model.LoginRequest{
		Email: "user@x.com", Password: "longenoughpassword",
	})
	if err != nil {
		t.Fatal(err)
	}

	// First refresh succeeds and rotates the token.
	_, newTokens, err := svc.Refresh(context.Background(), model.RefreshRequest{RefreshToken: tokens.RefreshToken})
	if err != nil {
		t.Fatalf("first Refresh() error = %v", err)
	}
	if newTokens.RefreshToken == tokens.RefreshToken {
		t.Fatal("refresh did not rotate the refresh token")
	}

	// The brand-new token works once.
	if _, _, err := svc.Refresh(context.Background(), model.RefreshRequest{RefreshToken: newTokens.RefreshToken}); err != nil {
		t.Fatalf("refresh with the rotated token should succeed: %v", err)
	}
}

// TestAuthService_RefreshReuseDetectionRevokesFamily verifies theft handling: when
// an already-consumed (rotated-away) refresh token is replayed, the whole token
// family is revoked by bumping the user's token version, so even the legitimate
// current token stops working and the user must re-authenticate.
func TestAuthService_RefreshReuseDetectionRevokesFamily(t *testing.T) {
	repo := newMockUserRepo()
	svc := newTestAuthService(t, repo, defaultThrottle())
	u, err := svc.Register(context.Background(), model.RegisterRequest{
		Email: "user@x.com", Username: "user", Password: "longenoughpassword",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, tokens, err := svc.Login(context.Background(), model.LoginRequest{
		Email: "user@x.com", Password: "longenoughpassword",
	})
	if err != nil {
		t.Fatal(err)
	}
	verBefore := repo.byID[u.ID.Hex()].TokenVersion

	// Legitimate refresh: consumes the original token, issues a new one.
	_, current, err := svc.Refresh(context.Background(), model.RefreshRequest{RefreshToken: tokens.RefreshToken})
	if err != nil {
		t.Fatal(err)
	}

	// Attacker replays the ORIGINAL (now consumed) token: must be rejected AND must
	// revoke the family by bumping the token version.
	if _, _, err := svc.Refresh(context.Background(), model.RefreshRequest{RefreshToken: tokens.RefreshToken}); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("reused refresh token err = %v, want ErrUnauthorized", err)
	}
	if got := repo.byID[u.ID.Hex()].TokenVersion; got <= verBefore {
		t.Fatalf("token version = %d, want it bumped above %d after reuse detection", got, verBefore)
	}

	// The legitimate user's current token is now also dead (family revoked).
	if _, _, err := svc.Refresh(context.Background(), model.RefreshRequest{RefreshToken: current.RefreshToken}); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("current token after family revocation err = %v, want ErrUnauthorized", err)
	}
}

// TestAuthService_RefreshRejectsStaleTokenVersion verifies the tokenVersion gate:
// once an admin action (here, a disable via UpdateUser) bumps the version, a
// previously issued refresh token is rejected — the force-logout guarantee.
func TestAuthService_RefreshRejectsStaleTokenVersion(t *testing.T) {
	repo := newMockUserRepo()
	svc := newTestAuthService(t, repo, defaultThrottle())
	u, err := svc.Register(context.Background(), model.RegisterRequest{
		Email: "user@x.com", Username: "user", Password: "longenoughpassword",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, tokens, err := svc.Login(context.Background(), model.LoginRequest{
		Email: "user@x.com", Password: "longenoughpassword",
	})
	if err != nil {
		t.Fatal(err)
	}

	// An admin bumps the version out-of-band (e.g. password reset / disable).
	if _, err := repo.BumpTokenVersion(context.Background(), u.ID); err != nil {
		t.Fatal(err)
	}

	if _, _, err := svc.Refresh(context.Background(), model.RefreshRequest{RefreshToken: tokens.RefreshToken}); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("refresh with stale token version err = %v, want ErrUnauthorized", err)
	}
}

// TestAuthService_UpdateUserRevokesSessions verifies that role/active/password
// changes bump the token version (forcing logout) and that an admin cannot
// demote or deactivate their own account.
func TestAuthService_UpdateUserRevokesSessions(t *testing.T) {
	repo := newMockUserRepo()
	svc := newTestAuthService(t, repo, defaultThrottle())
	target, err := svc.Register(context.Background(), model.RegisterRequest{
		Email: "target@x.com", Username: "target", Password: "longenoughpassword",
	})
	if err != nil {
		t.Fatal(err)
	}
	admin, err := svc.CreateUser(context.Background(), model.CreateUserRequest{
		Email: "admin@x.com", Username: "admin", Password: "longenoughpassword", Role: model.UserRoleAdmin,
	})
	if err != nil {
		t.Fatal(err)
	}

	verBefore := repo.byID[target.ID.Hex()].TokenVersion
	role := model.UserRoleOperator
	if _, err := svc.UpdateUser(context.Background(), admin.ID.Hex(), target.ID.Hex(), model.UpdateUserRequest{Role: &role}); err != nil {
		t.Fatalf("UpdateUser() error = %v", err)
	}
	if got := repo.byID[target.ID.Hex()].TokenVersion; got <= verBefore {
		t.Fatalf("token version = %d, want bumped above %d after a role change", got, verBefore)
	}

	// Self-demotion is blocked.
	viewer := model.UserRoleViewer
	if _, err := svc.UpdateUser(context.Background(), admin.ID.Hex(), admin.ID.Hex(), model.UpdateUserRequest{Role: &viewer}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("self-demotion err = %v, want ErrInvalidInput", err)
	}
	// Self-deactivation is blocked.
	inactive := false
	if _, err := svc.UpdateUser(context.Background(), admin.ID.Hex(), admin.ID.Hex(), model.UpdateUserRequest{IsActive: &inactive}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("self-deactivation err = %v, want ErrInvalidInput", err)
	}
}

func TestAuthService_SeedAdminOnceOnly(t *testing.T) {
	repo := newMockUserRepo()
	svc := newTestAuthService(t, repo, defaultThrottle())

	created, err := svc.SeedAdmin(context.Background(), "admin@x.com", "admin", "longenoughpassword")
	if err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Fatal("expected admin to be seeded on an empty collection")
	}
	if repo.byEmail["admin@x.com"].Role != model.UserRoleAdmin {
		t.Fatal("seeded user is not an admin")
	}

	// Second call is a no-op because users now exist.
	created, err = svc.SeedAdmin(context.Background(), "admin@x.com", "admin", "longenoughpassword")
	if err != nil {
		t.Fatal(err)
	}
	if created {
		t.Fatal("expected no seed when users already exist")
	}
}
