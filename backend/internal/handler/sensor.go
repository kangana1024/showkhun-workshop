package handler

import (
	"context"
	"errors"

	"github.com/kangana1024/showkhun-workshop/backend/internal/httpx"
	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/ratelimit"
	"github.com/kangana1024/showkhun-workshop/backend/internal/service"
	"github.com/kangana1024/showkhun-workshop/backend/internal/validate"

	"github.com/gofiber/fiber/v2"
)

// SensorService is the subset of the sensor service the handler depends on.
type SensorService interface {
	Ingest(ctx context.Context, r model.SensorReading) error
	IngestBatch(ctx context.Context, readings []model.SensorReading) (int, error)
}

// SensorHandler serves the /sensors routes and enforces per-device rate limits.
type SensorHandler struct {
	svc          SensorService
	limiter      *ratelimit.Limiter
	maxBatchSize int
}

// NewSensorHandler constructs a SensorHandler. The limiter is keyed on device id
// so each device is throttled independently.
func NewSensorHandler(svc SensorService, limiter *ratelimit.Limiter, maxBatchSize int) *SensorHandler {
	if maxBatchSize < 1 {
		maxBatchSize = 500
	}
	return &SensorHandler{svc: svc, limiter: limiter, maxBatchSize: maxBatchSize}
}

// Register mounts the sensor routes onto the given router.
func (h *SensorHandler) Register(r fiber.Router) {
	g := r.Group("/sensors")
	g.Post("/data", h.Ingest)
	g.Post("/data/batch", h.IngestBatch)
}

// Ingest handles POST /sensors/data for a single reading.
func (h *SensorHandler) Ingest(c *fiber.Ctx) error {
	var r model.SensorReading
	if err := c.BodyParser(&r); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "invalid JSON body")
	}
	if err := validate.Struct(r); err != nil {
		return writeValidationError(c, err)
	}

	// Throttle per device before doing any work.
	if !h.limiter.Allow(r.DeviceID) {
		return rateLimited(c)
	}

	if err := h.svc.Ingest(c.UserContext(), r); err != nil {
		return mapSensorError(c, err)
	}
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"data": fiber.Map{"accepted": 1},
	})
}

// IngestBatch handles POST /sensors/data/batch for many readings.
func (h *SensorHandler) IngestBatch(c *fiber.Ctx) error {
	var req model.SensorBatchRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "invalid JSON body")
	}
	if len(req.Readings) > h.maxBatchSize {
		return httpx.Error(c, fiber.StatusRequestEntityTooLarge, "batch exceeds the maximum size")
	}
	if err := validate.Struct(req); err != nil {
		return writeValidationError(c, err)
	}

	// Count readings per device, then charge each device's bucket once per
	// reading. If any device is over its limit the whole batch is rejected so a
	// device cannot smuggle extra readings inside a batch.
	perDevice := make(map[string]int, len(req.Readings))
	for _, r := range req.Readings {
		perDevice[r.DeviceID]++
	}
	for deviceID, n := range perDevice {
		for i := 0; i < n; i++ {
			if !h.limiter.Allow(deviceID) {
				return rateLimited(c)
			}
		}
	}

	accepted, err := h.svc.IngestBatch(c.UserContext(), req.Readings)
	if err != nil {
		return mapSensorError(c, err)
	}
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"data": fiber.Map{"accepted": accepted},
	})
}

// rateLimited writes the standard 429 response.
func rateLimited(c *fiber.Ctx) error {
	return httpx.Error(c, fiber.StatusTooManyRequests, "rate limit exceeded for device")
}

// mapSensorError maps ingestion errors to HTTP responses.
func mapSensorError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrNotFound):
		return httpx.Error(c, fiber.StatusNotFound, "device is not registered")
	case errors.Is(err, service.ErrDeviceDisabled):
		return httpx.Error(c, fiber.StatusForbidden, "device is disabled")
	default:
		return httpx.Error(c, fiber.StatusBadGateway, "failed to persist sensor data")
	}
}
