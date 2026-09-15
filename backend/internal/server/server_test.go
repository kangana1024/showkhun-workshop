package server

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/auth"
	"github.com/kangana1024/showkhun-workshop/backend/internal/handler"
	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/ratelimit"
	"github.com/kangana1024/showkhun-workshop/backend/internal/repository"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// stubAuthService satisfies handler.AuthService for the routing test. It returns
// canned data so the test can focus purely on the route-level RBAC wiring rather
// than business logic.
type stubAuthService struct{}

func (stubAuthService) Register(context.Context, model.RegisterRequest) (*model.User, error) {
	return &model.User{ID: bson.NewObjectID()}, nil
}
func (stubAuthService) Login(context.Context, model.LoginRequest) (*model.User, auth.IssuedTokens, error) {
	return &model.User{ID: bson.NewObjectID()}, auth.IssuedTokens{}, nil
}
func (stubAuthService) Refresh(context.Context, model.RefreshRequest) (*model.User, auth.IssuedTokens, error) {
	return &model.User{ID: bson.NewObjectID()}, auth.IssuedTokens{}, nil
}
func (stubAuthService) GetByID(context.Context, string) (*model.User, error) {
	return &model.User{ID: bson.NewObjectID()}, nil
}
func (stubAuthService) CreateUser(context.Context, model.CreateUserRequest) (*model.User, error) {
	return &model.User{ID: bson.NewObjectID()}, nil
}
func (stubAuthService) ListUsers(context.Context, repository.UserListParams) ([]model.User, int64, error) {
	return nil, 0, nil
}
func (stubAuthService) UpdateUser(context.Context, string, string, model.UpdateUserRequest) (*model.User, error) {
	return &model.User{ID: bson.NewObjectID()}, nil
}
func (stubAuthService) DeleteUser(context.Context, string) error { return nil }

// newTestTokenManager builds a token manager for the routing test.
func newTestTokenManager(t *testing.T) *auth.TokenManager {
	t.Helper()
	tm, err := auth.NewTokenManager("server-test-secret-at-least-32-bytes-xx", "test", 15*time.Minute, time.Hour, 0)
	if err != nil {
		t.Fatal(err)
	}
	return tm
}

func bearerFor(t *testing.T, tm *auth.TokenManager, role model.UserRole) string {
	t.Helper()
	tokens, err := tm.Issue(&model.User{ID: bson.NewObjectID(), Role: role})
	if err != nil {
		t.Fatal(err)
	}
	return "Bearer " + tokens.AccessToken
}

// buildRoutedApp reproduces the protected route tree (auth middleware, mutation
// guard, admin-scoped /users group) without needing real datastores, so the test
// exercises exactly the wiring in registerRoutes.
func buildRoutedApp(t *testing.T, tm *auth.TokenManager) *fiber.App {
	t.Helper()
	app := fiber.New()
	v1 := app.Group("/api/v1")

	ah := handler.NewAuthHandler(stubAuthService{}, tm)
	ah.RegisterPublic(v1, handler.AuthRateLimiters{})

	deps := Dependencies{AuthEnabled: true, TokenManager: tm}
	protected := protectedRouter(v1, deps)

	ah.RegisterMe(protected)
	ah.RegisterUsers(protected, adminGuard(deps))

	// A representative feature group with a read (GET) and a mutation (POST), to
	// assert the method-based RBAC and confirm the admin guard on /users does NOT
	// leak onto sibling groups.
	g := protected.Group("/devices")
	g.Get("/", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	g.Post("/", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusCreated) })

	return app
}

func reqStatus(t *testing.T, app *fiber.App, method, path, authHeader string) int {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	if authHeader != "" {
		req.Header.Set(fiber.HeaderAuthorization, authHeader)
	}
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}

func TestProtectedRoutes_RBACMatrix(t *testing.T) {
	tm := newTestTokenManager(t)
	app := buildRoutedApp(t, tm)

	admin := bearerFor(t, tm, model.UserRoleAdmin)
	operator := bearerFor(t, tm, model.UserRoleOperator)
	viewer := bearerFor(t, tm, model.UserRoleViewer)

	tests := []struct {
		name   string
		method string
		path   string
		auth   string
		want   int
	}{
		// Authentication.
		{"no token read", fiber.MethodGet, "/api/v1/devices/", "", fiber.StatusUnauthorized},
		{"garbage token", fiber.MethodGet, "/api/v1/devices/", "Bearer x.y.z", fiber.StatusUnauthorized},
		// Reads: any authenticated user.
		{"viewer read", fiber.MethodGet, "/api/v1/devices/", viewer, fiber.StatusOK},
		{"operator read", fiber.MethodGet, "/api/v1/devices/", operator, fiber.StatusOK},
		{"admin read", fiber.MethodGet, "/api/v1/devices/", admin, fiber.StatusOK},
		// Mutations: operator+.
		{"viewer mutate denied", fiber.MethodPost, "/api/v1/devices/", viewer, fiber.StatusForbidden},
		{"operator mutate", fiber.MethodPost, "/api/v1/devices/", operator, fiber.StatusCreated},
		{"admin mutate", fiber.MethodPost, "/api/v1/devices/", admin, fiber.StatusCreated},
		// /auth/me: any authenticated user (proves admin guard did not leak).
		{"viewer me", fiber.MethodGet, "/api/v1/auth/me", viewer, fiber.StatusOK},
		// /users: admin only.
		{"viewer users denied", fiber.MethodGet, "/api/v1/users/", viewer, fiber.StatusForbidden},
		{"operator users denied", fiber.MethodGet, "/api/v1/users/", operator, fiber.StatusForbidden},
		{"admin users allowed", fiber.MethodGet, "/api/v1/users/", admin, fiber.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := reqStatus(t, app, tt.method, tt.path, tt.auth); got != tt.want {
				t.Fatalf("%s %s = %d, want %d", tt.method, tt.path, got, tt.want)
			}
		})
	}
}

// TestAuthEndpointsRateLimited proves the IP-keyed rate limiter is wired onto the
// public auth endpoints: a burst of login attempts past the limit returns 429
// from the limiter (before the handler runs), and the limit is per-IP.
func TestAuthEndpointsRateLimited(t *testing.T) {
	tm := newTestTokenManager(t)
	// ProxyHeader makes c.IP() read X-Forwarded-For so the test can drive distinct
	// client IPs deterministically (app.Test's connection has no real RemoteAddr).
	app := fiber.New(fiber.Config{ProxyHeader: fiber.HeaderXForwardedFor})
	v1 := app.Group("/api/v1")
	ah := handler.NewAuthHandler(stubAuthService{}, tm)
	ah.RegisterPublic(v1, handler.AuthRateLimiters{
		Login:    ratelimit.FiberMiddleware(3, time.Minute),
		Register: ratelimit.FiberMiddleware(3, time.Minute),
		Refresh:  ratelimit.FiberMiddleware(3, time.Minute),
	})

	post := func(ip string) int {
		req := httptest.NewRequest(fiber.MethodPost, "/api/v1/auth/login",
			strings.NewReader(`{"email":"a@b.com","password":"longenoughpassword"}`))
		req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
		req.Header.Set(fiber.HeaderXForwardedFor, ip)
		resp, err := app.Test(req, -1)
		if err != nil {
			t.Fatalf("app.Test() error = %v", err)
		}
		defer func() { _ = resp.Body.Close() }()
		_, _ = io.Copy(io.Discard, resp.Body)
		return resp.StatusCode
	}

	for i := 0; i < 3; i++ {
		if got := post("203.0.113.7"); got == fiber.StatusTooManyRequests {
			t.Fatalf("request %d was rate-limited too early (got 429)", i+1)
		}
	}
	if got := post("203.0.113.7"); got != fiber.StatusTooManyRequests {
		t.Fatalf("4th login from same IP = %d, want 429", got)
	}
	// A different IP is unaffected by the first IP's exhausted bucket.
	if got := post("203.0.113.8"); got == fiber.StatusTooManyRequests {
		t.Fatalf("different IP = %d, want not 429 (independent bucket)", got)
	}
}

// TestPublicAuthRoutesAreUnauthenticated confirms register/login/refresh are
// reachable WITHOUT a token (they sit outside the auth middleware). An empty body
// yields a 400/422 from the handler's own validation — the point is simply that
// the request is NOT rejected with 401 by the auth gate.
func TestPublicAuthRoutesAreUnauthenticated(t *testing.T) {
	tm := newTestTokenManager(t)
	app := buildRoutedApp(t, tm)

	for _, path := range []string{"/api/v1/auth/login", "/api/v1/auth/register", "/api/v1/auth/refresh"} {
		if got := reqStatus(t, app, fiber.MethodPost, path, ""); got == fiber.StatusUnauthorized {
			t.Fatalf("POST %s without a token returned 401; public auth route must not be gated", path)
		}
	}
}
