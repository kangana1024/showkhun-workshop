package auth

import (
	"io"
	"net/http/httptest"
	"testing"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// buildApp wires a Fiber app with the auth middleware and an optional role guard
// on a single test route that echoes the authenticated principal's id.
func buildApp(tm *TokenManager, required *model.UserRole) *fiber.App {
	app := fiber.New()
	g := app.Group("/api")
	g.Use(Middleware(tm))
	if required != nil {
		g.Use(RequireRole(*required))
	}
	g.Get("/resource", func(c *fiber.Ctx) error {
		p, _ := PrincipalFrom(c)
		return c.SendString(p.UserID)
	})
	return app
}

func issueFor(t *testing.T, tm *TokenManager, role model.UserRole) (string, string) {
	t.Helper()
	id := bson.NewObjectID()
	tokens, err := tm.Issue(&model.User{ID: id, Role: role})
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	return tokens.AccessToken, id.Hex()
}

func do(t *testing.T, app *fiber.App, authHeader string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(fiber.MethodGet, "/api/resource", nil)
	if authHeader != "" {
		req.Header.Set(fiber.HeaderAuthorization, authHeader)
	}
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

func TestMiddleware_Authentication(t *testing.T) {
	tm := newTestManager(t)
	access, userID := issueFor(t, tm, model.UserRoleViewer)

	tests := []struct {
		name       string
		header     string
		wantStatus int
	}{
		{name: "no header", header: "", wantStatus: fiber.StatusUnauthorized},
		{name: "wrong scheme", header: "Token " + access, wantStatus: fiber.StatusUnauthorized},
		{name: "empty bearer", header: "Bearer ", wantStatus: fiber.StatusUnauthorized},
		{name: "garbage token", header: "Bearer not.a.jwt", wantStatus: fiber.StatusUnauthorized},
		{name: "valid token", header: "Bearer " + access, wantStatus: fiber.StatusOK},
		{name: "case-insensitive scheme", header: "bearer " + access, wantStatus: fiber.StatusOK},
	}

	app := buildApp(tm, nil)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := do(t, app, tt.header)
			if status != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %q)", status, tt.wantStatus, body)
			}
			if status == fiber.StatusOK && body != userID {
				t.Fatalf("body = %q, want principal id %q", body, userID)
			}
		})
	}
}

func TestMiddleware_RefreshTokenRejectedAsAccess(t *testing.T) {
	tm := newTestManager(t)
	tokens, err := tm.Issue(&model.User{ID: bson.NewObjectID(), Role: model.UserRoleAdmin})
	if err != nil {
		t.Fatal(err)
	}
	app := buildApp(tm, nil)
	status, _ := do(t, app, "Bearer "+tokens.RefreshToken)
	if status != fiber.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 (a refresh token must not authenticate API calls)", status)
	}
}

func TestRequireRole_AllowDeny(t *testing.T) {
	tm := newTestManager(t)
	operator := model.UserRoleOperator

	tests := []struct {
		name       string
		role       model.UserRole
		wantStatus int
	}{
		{name: "admin allowed (exceeds operator)", role: model.UserRoleAdmin, wantStatus: fiber.StatusOK},
		{name: "operator allowed (meets operator)", role: model.UserRoleOperator, wantStatus: fiber.StatusOK},
		{name: "viewer denied (below operator)", role: model.UserRoleViewer, wantStatus: fiber.StatusForbidden},
	}

	app := buildApp(tm, &operator)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			access, _ := issueFor(t, tm, tt.role)
			status, body := do(t, app, "Bearer "+access)
			if status != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %q)", status, tt.wantStatus, body)
			}
		})
	}
}

func TestRequireRole_AdminGate(t *testing.T) {
	tm := newTestManager(t)
	admin := model.UserRoleAdmin
	app := buildApp(tm, &admin)

	adminTok, _ := issueFor(t, tm, model.UserRoleAdmin)
	if status, _ := do(t, app, "Bearer "+adminTok); status != fiber.StatusOK {
		t.Fatalf("admin status = %d, want 200", status)
	}
	opTok, _ := issueFor(t, tm, model.UserRoleOperator)
	if status, _ := do(t, app, "Bearer "+opTok); status != fiber.StatusForbidden {
		t.Fatalf("operator-on-admin-route status = %d, want 403", status)
	}
}
