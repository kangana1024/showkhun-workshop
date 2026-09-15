package auth

import (
	"strings"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"

	"github.com/gofiber/fiber/v2"
)

// principalKey is the Fiber locals key under which the authenticated Principal is
// stored. It is unexported so only this package can set it, and handlers read it
// through PrincipalFrom.
const principalKey = "auth.principal"

// Middleware builds Fiber middleware that authenticates a request from its
// Bearer access token and stores the resulting Principal on the context. A
// missing or invalid token is rejected with 401 before any handler runs; the
// error message is intentionally generic so it never reveals why a token failed.
//
// Authentication (who you are) lives here; authorisation (what you may do) is
// enforced separately by RequireRole so individual route groups can demand a
// minimum role.
func Middleware(tm *TokenManager) fiber.Handler {
	return func(c *fiber.Ctx) error {
		raw, ok := bearerToken(c)
		if !ok {
			return unauthorized(c)
		}
		claims, err := tm.Verify(raw, AccessToken)
		if err != nil {
			// Do not leak whether the token was expired, malformed or had the wrong
			// type — every failure is a flat 401.
			return unauthorized(c)
		}
		c.Locals(principalKey, Principal{
			UserID: claims.Subject,
			Role:   claims.Role,
		})
		return c.Next()
	}
}

// RequireRole builds middleware that allows the request only if the
// authenticated principal holds at least the required role. It must be mounted
// after Middleware. Authorisation is enforced here, server-side; the client's
// role claim is verified as part of the signed token and never trusted from any
// other source.
func RequireRole(required model.UserRole) fiber.Handler {
	return func(c *fiber.Ctx) error {
		p, ok := PrincipalFrom(c)
		if !ok {
			// No principal means Middleware did not run (or rejected) — fail closed.
			return unauthorized(c)
		}
		if !RoleAtLeast(p.Role, required) {
			return forbidden(c)
		}
		return c.Next()
	}
}

// PrincipalFrom returns the authenticated Principal previously stored by
// Middleware, if any.
func PrincipalFrom(c *fiber.Ctx) (Principal, bool) {
	p, ok := c.Locals(principalKey).(Principal)
	return p, ok
}

// bearerToken extracts the credential from an "Authorization: Bearer <token>"
// header. The scheme match is case-insensitive per RFC 7235.
func bearerToken(c *fiber.Ctx) (string, bool) {
	h := c.Get(fiber.HeaderAuthorization)
	if h == "" {
		return "", false
	}
	const prefix = "bearer "
	if len(h) <= len(prefix) || !strings.EqualFold(h[:len(prefix)], prefix) {
		return "", false
	}
	token := strings.TrimSpace(h[len(prefix):])
	if token == "" {
		return "", false
	}
	return token, true
}

func unauthorized(c *fiber.Ctx) error {
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"error": fiber.Map{
			"code":    fiber.StatusUnauthorized,
			"message": "authentication required",
		},
	})
}

func forbidden(c *fiber.Ctx) error {
	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
		"error": fiber.Map{
			"code":    fiber.StatusForbidden,
			"message": "insufficient permissions",
		},
	})
}
