package ratelimit

import (
	"io"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
)

func doGet(t *testing.T, app *fiber.App, ip string) int {
	t.Helper()
	req := httptest.NewRequest(fiber.MethodGet, "/", nil)
	// The app under test is configured with ProxyHeader=X-Forwarded-For, so c.IP()
	// reads this header. This makes the per-IP key deterministic in the test
	// (app.Test's fake connection has no meaningful RemoteAddr).
	req.Header.Set(fiber.HeaderXForwardedFor, ip)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}

// TestFiberMiddleware_Returns429AfterBurst verifies the IP-keyed limiter allows a
// burst up to the limit then returns 429, and that a different IP is unaffected.
func TestFiberMiddleware_Returns429AfterBurst(t *testing.T) {
	app := fiber.New(fiber.Config{ProxyHeader: fiber.HeaderXForwardedFor})
	app.Use(FiberMiddleware(3, time.Minute))
	app.Get("/", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

	for i := 0; i < 3; i++ {
		if got := doGet(t, app, "10.0.0.1"); got != fiber.StatusOK {
			t.Fatalf("request %d for 10.0.0.1 = %d, want 200", i+1, got)
		}
	}
	if got := doGet(t, app, "10.0.0.1"); got != fiber.StatusTooManyRequests {
		t.Fatalf("4th request for 10.0.0.1 = %d, want 429", got)
	}

	// A different client IP has its own bucket and is still allowed.
	if got := doGet(t, app, "10.0.0.2"); got != fiber.StatusOK {
		t.Fatalf("first request for 10.0.0.2 = %d, want 200 (independent bucket)", got)
	}
}
