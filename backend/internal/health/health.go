// Package health provides liveness and readiness HTTP handlers.
//
// At this stage of the workshop the platform has no downstream dependencies
// wired in yet, so the handlers report a static healthy status. As MongoDB,
// InfluxDB and the MQTT broker are added in later steps, their reachability
// checks should be registered here.
package health

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

// Response is the JSON body returned by the health and ping endpoints.
type Response struct {
	Status    string    `json:"status"`
	Service   string    `json:"service"`
	Version   string    `json:"version"`
	Timestamp time.Time `json:"timestamp"`
}

// Handler holds the metadata reported by the health endpoints.
type Handler struct {
	service string
	version string
}

// NewHandler creates a health handler that reports the given service name and
// version in its responses.
func NewHandler(service, version string) *Handler {
	return &Handler{service: service, version: version}
}

// Healthz is a liveness probe. It always returns 200 while the process is able
// to serve requests.
func (h *Handler) Healthz(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(Response{
		Status:    "ok",
		Service:   h.service,
		Version:   h.version,
		Timestamp: time.Now().UTC(),
	})
}

// Ping is a simple application-level reachability check under the API prefix.
func (h *Handler) Ping(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":   "pong",
		"service":   h.service,
		"timestamp": time.Now().UTC(),
	})
}
