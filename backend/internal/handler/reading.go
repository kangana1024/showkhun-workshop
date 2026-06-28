package handler

import (
	"context"
	"errors"

	"github.com/kangana1024/showkhun-workshop/backend/internal/database"
	"github.com/kangana1024/showkhun-workshop/backend/internal/httpx"
	"github.com/kangana1024/showkhun-workshop/backend/internal/service"
	"github.com/kangana1024/showkhun-workshop/backend/internal/tsquery"

	"github.com/gofiber/fiber/v2"
)

// ReadingService is the subset of the reading service the handler depends on.
type ReadingService interface {
	DeviceReadings(ctx context.Context, deviceID string, req tsquery.Request) ([]database.ReadingRow, error)
	Query(ctx context.Context, req tsquery.Request) ([]database.ReadingRow, error)
}

// ReadingHandler serves the InfluxDB read endpoints. It owns the query bounds so
// every request is clamped to the configured ceilings before reaching InfluxDB.
type ReadingHandler struct {
	svc                ReadingService
	bounds             tsquery.Bounds
	defaultBucket      string
	downsampleBucket   string
	defaultMeasurement string
}

// NewReadingHandler constructs a ReadingHandler.
func NewReadingHandler(svc ReadingService, bounds tsquery.Bounds, defaultBucket, downsampleBucket, defaultMeasurement string) *ReadingHandler {
	return &ReadingHandler{
		svc:                svc,
		bounds:             bounds,
		defaultBucket:      defaultBucket,
		downsampleBucket:   downsampleBucket,
		defaultMeasurement: defaultMeasurement,
	}
}

// Register mounts the read routes.
func (h *ReadingHandler) Register(r fiber.Router) {
	r.Get("/devices/:id/readings", h.DeviceReadings)
	r.Get("/sensors/query", h.Query)
}

// DeviceReadings handles GET /devices/:id/readings. The :id here is the
// human-readable device_id (the time-series tag), matching how readings are
// stored; the device is validated against the registry by the service.
func (h *ReadingHandler) DeviceReadings(c *fiber.Ctx) error {
	deviceID := c.Params("id")

	raw := h.rawFromCtx(c)
	// The device id comes from the path, not the query string, so callers cannot
	// override it here.
	raw.DeviceID = ""

	req, err := tsquery.Parse(raw, h.bucketFor(c), h.defaultMeasurement, h.bounds)
	if err != nil {
		return mapReadingError(c, err)
	}

	rows, err := h.svc.DeviceReadings(c.UserContext(), deviceID, req)
	if err != nil {
		return mapReadingError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": rows,
		"meta": h.meta(req, len(rows)),
	})
}

// Query handles GET /sensors/query: a generic, bounded read across the bucket.
func (h *ReadingHandler) Query(c *fiber.Ctx) error {
	raw := h.rawFromCtx(c)
	req, err := tsquery.Parse(raw, h.bucketFor(c), h.defaultMeasurement, h.bounds)
	if err != nil {
		return mapReadingError(c, err)
	}

	rows, err := h.svc.Query(c.UserContext(), req)
	if err != nil {
		return mapReadingError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": rows,
		"meta": h.meta(req, len(rows)),
	})
}

// rawFromCtx collects the raw query parameters from the request.
func (h *ReadingHandler) rawFromCtx(c *fiber.Ctx) tsquery.RawParams {
	return tsquery.RawParams{
		Measurement: c.Query("measurement"),
		DeviceID:    c.Query("device_id"),
		Field:       c.Query("field"),
		Range:       c.Query("range"),
		Window:      c.Query("window"),
		Aggregate:   c.Query("aggregate"),
		Limit:       c.Query("limit"),
	}
}

// bucketFor selects the source bucket. A request may opt into the downsampled
// bucket with ?source=downsampled; any other value uses the raw bucket. Callers
// cannot name an arbitrary bucket, which keeps reads confined to known stores.
func (h *ReadingHandler) bucketFor(c *fiber.Ctx) string {
	if c.Query("source") == "downsampled" && h.downsampleBucket != "" {
		return h.downsampleBucket
	}
	return h.defaultBucket
}

// meta echoes the effective (clamped) query parameters so clients can see what
// was actually run.
func (h *ReadingHandler) meta(req tsquery.Request, count int) fiber.Map {
	m := fiber.Map{
		"bucket":      req.Bucket,
		"measurement": req.Measurement,
		"range":       req.Range.String(),
		"limit":       req.Limit,
		"count":       count,
	}
	if req.Field != "" {
		m["field"] = req.Field
	}
	if req.Window > 0 {
		m["window"] = req.Window.String()
		m["aggregate"] = string(req.Aggregate)
	}
	return m
}

// mapReadingError maps read errors to HTTP responses.
func mapReadingError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, tsquery.ErrInvalid):
		return httpx.Error(c, fiber.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrNotFound):
		return httpx.Error(c, fiber.StatusNotFound, "device is not registered")
	default:
		return httpx.Error(c, fiber.StatusBadGateway, "failed to query time-series store")
	}
}
