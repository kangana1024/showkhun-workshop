package ratelimit

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

// FiberMiddleware returns Fiber middleware that throttles requests per client IP
// using a token-bucket Limiter. It is intended for unauthenticated, abuse-prone
// endpoints (login, register, refresh) where there is no per-account principal to
// key on yet. A blocked request receives a 429 in the canonical error envelope
// without ever reaching the handler, so credential-stuffing and registration
// floods are bounded at the edge.
//
// The key is the client IP from c.IP(); deployments behind a proxy must configure
// Fiber's ProxyHeader/trusted-proxy settings so c.IP() reflects the real client.
func FiberMiddleware(limit int, window time.Duration) fiber.Handler {
	l := New(limit, window)
	return func(c *fiber.Ctx) error {
		if !l.Allow(c.IP()) {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": fiber.Map{
					"code":    fiber.StatusTooManyRequests,
					"message": "too many requests; slow down and try again later",
				},
			})
		}
		return c.Next()
	}
}
