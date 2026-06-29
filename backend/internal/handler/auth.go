package handler

import (
	"context"
	"errors"
	"strconv"

	"github.com/kangana1024/showkhun-workshop/backend/internal/auth"
	"github.com/kangana1024/showkhun-workshop/backend/internal/httpx"
	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/repository"
	"github.com/kangana1024/showkhun-workshop/backend/internal/service"
	"github.com/kangana1024/showkhun-workshop/backend/internal/validate"

	"github.com/gofiber/fiber/v2"
)

// AuthService is the subset of the auth service the handler depends on.
type AuthService interface {
	Register(ctx context.Context, req model.RegisterRequest) (*model.User, error)
	Login(ctx context.Context, req model.LoginRequest) (*model.User, auth.IssuedTokens, error)
	Refresh(ctx context.Context, req model.RefreshRequest) (*model.User, auth.IssuedTokens, error)
	GetByID(ctx context.Context, id string) (*model.User, error)
	CreateUser(ctx context.Context, req model.CreateUserRequest) (*model.User, error)
	ListUsers(ctx context.Context, p repository.UserListParams) ([]model.User, int64, error)
	UpdateUser(ctx context.Context, actorID, id string, req model.UpdateUserRequest) (*model.User, error)
	DeleteUser(ctx context.Context, id string) error
}

// AuthHandler serves the /auth routes (registration, login, refresh, profile)
// and the admin-only /users routes. Route-level RBAC is applied by the server
// when these are mounted; the handler itself stays transport-thin.
type AuthHandler struct {
	svc      AuthService
	tokenMgr *auth.TokenManager
}

// NewAuthHandler constructs an AuthHandler. The TokenManager is needed only to
// read the access-token TTL reported to clients in the login response.
func NewAuthHandler(svc AuthService, tokenMgr *auth.TokenManager) *AuthHandler {
	return &AuthHandler{svc: svc, tokenMgr: tokenMgr}
}

// AuthRateLimiters bundles the per-route rate-limit middleware applied to the
// public auth endpoints. Each is keyed by client IP. login/register are strict
// (they gate credential stuffing and registration floods); refresh is looser
// because a legitimate client refreshes frequently. A nil guard means "no limit",
// which keeps the handler usable in tests and in auth-disabled steps.
type AuthRateLimiters struct {
	Login    fiber.Handler
	Register fiber.Handler
	Refresh  fiber.Handler
}

// RegisterPublic mounts the unauthenticated auth endpoints (register, login,
// refresh). These must NOT sit behind the auth middleware. Per-route, IP-keyed
// rate limiters from rl are applied in front of each handler as the first line of
// defence; the per-account login throttle remains in the service as
// defence-in-depth.
func (h *AuthHandler) RegisterPublic(r fiber.Router, rl AuthRateLimiters) {
	g := r.Group("/auth")
	g.Post("/register", withGuard(rl.Register, h.Register)...)
	g.Post("/login", withGuard(rl.Login, h.Login)...)
	g.Post("/refresh", withGuard(rl.Refresh, h.Refresh)...)
}

// withGuard prepends an optional guard middleware to a handler, returning the
// variadic handler chain Fiber's Post expects. A nil guard yields just the
// handler.
func withGuard(guard fiber.Handler, h fiber.Handler) []fiber.Handler {
	if guard == nil {
		return []fiber.Handler{h}
	}
	return []fiber.Handler{guard, h}
}

// RegisterMe mounts the authenticated profile endpoint. Mount it behind the auth
// middleware.
func (h *AuthHandler) RegisterMe(r fiber.Router) {
	r.Get("/auth/me", h.Me)
}

// RegisterUsers mounts the admin-only user management endpoints under /users,
// applying the supplied guard middleware (an admin RBAC check) ONLY to this
// group. Passing the guard to Group("/users", guard) — rather than a bare
// Group("") — scopes it to these routes so it cannot leak onto sibling groups.
// Mount behind the auth middleware.
func (h *AuthHandler) RegisterUsers(r fiber.Router, guard fiber.Handler) {
	g := r.Group("/users", guard)
	g.Post("/", h.CreateUser)
	g.Get("/", h.ListUsers)
	g.Get("/:id", h.GetUser)
	g.Patch("/:id", h.UpdateUser)
	g.Delete("/:id", h.DeleteUser)
}

// Register handles POST /auth/register. Self-registration always creates a
// viewer; role escalation is admin-only.
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req model.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "invalid JSON body")
	}
	if err := validate.Struct(req); err != nil {
		return writeValidationError(c, err)
	}
	user, err := h.svc.Register(c.UserContext(), req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": user})
}

// Login handles POST /auth/login, returning the user and a token pair.
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "invalid JSON body")
	}
	if err := validate.Struct(req); err != nil {
		return writeValidationError(c, err)
	}
	user, tokens, err := h.svc.Login(c.UserContext(), req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(h.tokenResponse(user, tokens))
}

// Refresh handles POST /auth/refresh, rotating the token pair.
func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req model.RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "invalid JSON body")
	}
	if err := validate.Struct(req); err != nil {
		return writeValidationError(c, err)
	}
	user, tokens, err := h.svc.Refresh(c.UserContext(), req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(h.tokenResponse(user, tokens))
}

// Me handles GET /auth/me, returning the authenticated user's profile.
func (h *AuthHandler) Me(c *fiber.Ctx) error {
	p, ok := auth.PrincipalFrom(c)
	if !ok {
		return httpx.Error(c, fiber.StatusUnauthorized, "authentication required")
	}
	user, err := h.svc.GetByID(c.UserContext(), p.UserID)
	if err != nil {
		return mapAuthError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"data": user})
}

// CreateUser handles POST /users (admin only).
func (h *AuthHandler) CreateUser(c *fiber.Ctx) error {
	var req model.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "invalid JSON body")
	}
	if err := validate.Struct(req); err != nil {
		return writeValidationError(c, err)
	}
	user, err := h.svc.CreateUser(c.UserContext(), req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": user})
}

// ListUsers handles GET /users (admin only) with role/active filters.
func (h *AuthHandler) ListUsers(c *fiber.Ctx) error {
	p := repository.UserListParams{Limit: defaultLimit}

	if v := c.Query("role"); v != "" {
		role := model.UserRole(v)
		if !role.Valid() {
			return httpx.Error(c, fiber.StatusBadRequest, "invalid role filter")
		}
		p.Filter.Role = &role
	}
	if v := c.Query("is_active"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return httpx.Error(c, fiber.StatusBadRequest, "is_active must be true or false")
		}
		p.Filter.IsActive = &b
	}
	if v := c.Query("limit"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 1 {
			return httpx.Error(c, fiber.StatusBadRequest, "limit must be a positive integer")
		}
		if n > maxLimit {
			n = maxLimit
		}
		p.Limit = n
	}
	if v := c.Query("offset"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			return httpx.Error(c, fiber.StatusBadRequest, "offset must be a non-negative integer")
		}
		p.Offset = n
	}

	users, total, err := h.svc.ListUsers(c.UserContext(), p)
	if err != nil {
		return mapAuthError(c, err)
	}
	return httpx.List(c, users, httpx.Pagination{Total: total, Limit: p.Limit, Offset: p.Offset})
}

// GetUser handles GET /users/:id (admin only).
func (h *AuthHandler) GetUser(c *fiber.Ctx) error {
	user, err := h.svc.GetByID(c.UserContext(), c.Params("id"))
	if err != nil {
		return mapAuthError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"data": user})
}

// UpdateUser handles PATCH /users/:id (admin only). The acting admin's id is
// passed to the service so it can block self-demotion / self-deactivation.
func (h *AuthHandler) UpdateUser(c *fiber.Ctx) error {
	var req model.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "invalid JSON body")
	}
	if err := validate.Struct(req); err != nil {
		return writeValidationError(c, err)
	}
	var actorID string
	if p, ok := auth.PrincipalFrom(c); ok {
		actorID = p.UserID
	}
	user, err := h.svc.UpdateUser(c.UserContext(), actorID, c.Params("id"), req)
	if err != nil {
		return mapAuthError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"data": user})
}

// DeleteUser handles DELETE /users/:id (admin only). An admin cannot delete
// their own account, which prevents accidentally locking everyone out.
func (h *AuthHandler) DeleteUser(c *fiber.Ctx) error {
	if p, ok := auth.PrincipalFrom(c); ok && p.UserID == c.Params("id") {
		return httpx.Error(c, fiber.StatusBadRequest, "you cannot delete your own account")
	}
	if err := h.svc.DeleteUser(c.UserContext(), c.Params("id")); err != nil {
		return mapAuthError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// tokenResponse builds the JSON body returned by login and refresh.
func (h *AuthHandler) tokenResponse(user *model.User, tokens auth.IssuedTokens) fiber.Map {
	return fiber.Map{
		"data": fiber.Map{
			"user":          user,
			"access_token":  tokens.AccessToken,
			"refresh_token": tokens.RefreshToken,
			"token_type":    "Bearer",
			"expires_in":    int(h.tokenMgr.AccessTTL().Seconds()),
		},
	}
}

// mapAuthError maps auth/service errors to HTTP responses. Authentication
// failures return a single generic 401 message regardless of cause so the
// endpoints cannot be used to enumerate accounts.
func mapAuthError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrUnauthorized):
		return httpx.Error(c, fiber.StatusUnauthorized, "invalid credentials")
	case errors.Is(err, service.ErrLockedOut):
		return httpx.Error(c, fiber.StatusTooManyRequests,
			"too many failed attempts; try again later")
	case errors.Is(err, service.ErrForbidden):
		return httpx.Error(c, fiber.StatusForbidden, "insufficient permissions")
	case errors.Is(err, service.ErrNotFound):
		return httpx.Error(c, fiber.StatusNotFound, "user not found")
	case errors.Is(err, service.ErrConflict):
		return httpx.Error(c, fiber.StatusConflict, "a user with that email or username already exists")
	case errors.Is(err, service.ErrInvalidInput):
		return httpx.Error(c, fiber.StatusBadRequest, err.Error())
	default:
		return httpx.Error(c, fiber.StatusInternalServerError, "internal server error")
	}
}
