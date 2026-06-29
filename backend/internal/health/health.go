// Package health provides liveness and readiness HTTP handlers.
//
// Liveness (/healthz) reports that the process is up and additionally probes the
// downstream dependencies registered with the handler (MongoDB today; InfluxDB
// and the MQTT broker in later steps) so orchestrators only route traffic once
// the platform can actually serve it.
package health

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Checker reports whether a single downstream dependency is reachable. A nil
// error means healthy.
type Checker interface {
	Ping(ctx context.Context) error
}

// CheckerFunc adapts a plain function to the Checker interface.
type CheckerFunc func(ctx context.Context) error

// Ping implements Checker.
func (f CheckerFunc) Ping(ctx context.Context) error { return f(ctx) }

// namedChecker pairs a dependency name with its Checker.
type namedChecker struct {
	name    string
	checker Checker
}

// Response is the JSON body returned by the liveness endpoint.
type Response struct {
	Status    string    `json:"status"`
	Service   string    `json:"service"`
	Version   string    `json:"version"`
	Timestamp time.Time `json:"timestamp"`
}

// Handler holds the metadata and dependency checks reported by the endpoints.
type Handler struct {
	service string
	version string
	checks  []namedChecker
	timeout time.Duration
}

// NewHandler creates a health handler that reports the given service name and
// version in its responses.
func NewHandler(service, version string) *Handler {
	return &Handler{
		service: service,
		version: version,
		timeout: 3 * time.Second,
	}
}

// Register adds a named dependency check consulted by the liveness endpoint.
func (h *Handler) Register(name string, c Checker) *Handler {
	h.checks = append(h.checks, namedChecker{name: name, checker: c})
	return h
}

// Healthz reports overall health. It probes each registered dependency; if any
// is unreachable it responds 503 with a "degraded" status so callers can
// distinguish "process up" from "platform ready". With no dependencies it
// behaves as a plain liveness probe and always returns 200.
func (h *Handler) Healthz(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), h.timeout)
	defer cancel()

	deps := make(map[string]string, len(h.checks))
	overall := fiber.StatusOK
	status := "ok"
	for _, nc := range h.checks {
		if err := nc.checker.Ping(ctx); err != nil {
			deps[nc.name] = "unavailable"
			overall = fiber.StatusServiceUnavailable
			status = "degraded"
			continue
		}
		deps[nc.name] = "ok"
	}

	body := fiber.Map{
		"status":    status,
		"service":   h.service,
		"version":   h.version,
		"timestamp": time.Now().UTC(),
	}
	if len(deps) > 0 {
		body["dependencies"] = deps
	}
	return c.Status(overall).JSON(body)
}

// Ping is a simple application-level reachability check under the API prefix.
func (h *Handler) Ping(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":   "pong",
		"service":   h.service,
		"timestamp": time.Now().UTC(),
	})
}
