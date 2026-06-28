// Package handler contains the Fiber HTTP handlers. Handlers are thin: they
// parse and validate input, delegate to the service layer and translate the
// result (or error) into the shared JSON envelope.
package handler

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/kangana1024/showkhun-workshop/backend/internal/httpx"
	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/repository"
	"github.com/kangana1024/showkhun-workshop/backend/internal/service"
	"github.com/kangana1024/showkhun-workshop/backend/internal/validate"

	"github.com/gofiber/fiber/v2"
)

// maxBulkDevices caps how many devices a single bulk request may carry, bounding
// memory and request-processing cost.
const maxBulkDevices = 500

// defaultLimit and maxLimit bound page sizes for the list endpoint.
const (
	defaultLimit = 20
	maxLimit     = 100
)

// DeviceService is the subset of the device service the handler depends on.
type DeviceService interface {
	Create(ctx context.Context, req model.CreateDeviceRequest) (*model.Device, error)
	GetByID(ctx context.Context, id string) (*model.Device, error)
	List(ctx context.Context, p service.ListParams) ([]model.Device, int64, error)
	Update(ctx context.Context, id string, req model.UpdateDeviceRequest) (*model.Device, error)
	UpdateStatus(ctx context.Context, id string, status model.DeviceStatus) (*model.Device, error)
	Delete(ctx context.Context, id string) error
	BulkCreate(ctx context.Context, reqs []model.CreateDeviceRequest) (int, error)
}

// DeviceHandler serves the /devices routes.
type DeviceHandler struct {
	svc DeviceService
}

// NewDeviceHandler constructs a DeviceHandler.
func NewDeviceHandler(svc DeviceService) *DeviceHandler {
	return &DeviceHandler{svc: svc}
}

// Register mounts the device routes onto the given router.
func (h *DeviceHandler) Register(r fiber.Router) {
	g := r.Group("/devices")
	g.Post("/", h.Create)
	g.Post("/bulk", h.BulkCreate)
	g.Get("/", h.List)
	g.Get("/:id", h.GetByID)
	g.Put("/:id", h.Update)
	g.Patch("/:id/status", h.UpdateStatus)
	g.Delete("/:id", h.Delete)
}

// Create handles POST /devices.
func (h *DeviceHandler) Create(c *fiber.Ctx) error {
	var req model.CreateDeviceRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "invalid JSON body")
	}
	if err := validate.Struct(req); err != nil {
		return writeValidationError(c, err)
	}

	d, err := h.svc.Create(c.UserContext(), req)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": d})
}

// BulkCreate handles POST /devices/bulk.
func (h *DeviceHandler) BulkCreate(c *fiber.Ctx) error {
	var reqs []model.CreateDeviceRequest
	if err := c.BodyParser(&reqs); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "invalid JSON body: expected an array of devices")
	}
	if len(reqs) == 0 {
		return httpx.Error(c, fiber.StatusBadRequest, "at least one device is required")
	}
	if len(reqs) > maxBulkDevices {
		return httpx.Error(c, fiber.StatusRequestEntityTooLarge,
			"too many devices in one request (max "+strconv.Itoa(maxBulkDevices)+")")
	}
	// Validate every item up front so a single bad entry is reported clearly.
	for i := range reqs {
		if err := validate.Struct(reqs[i]); err != nil {
			var fe validate.FieldErrors
			if errors.As(err, &fe) {
				prefixed := make(map[string]string, len(fe))
				for k, v := range fe {
					prefixed["["+strconv.Itoa(i)+"]."+k] = v
				}
				return httpx.ValidationError(c, prefixed)
			}
			return httpx.Error(c, fiber.StatusUnprocessableEntity, err.Error())
		}
	}

	inserted, err := h.svc.BulkCreate(c.UserContext(), reqs)
	if err != nil {
		if errors.Is(err, service.ErrConflict) {
			// Partial success: some device_ids already existed.
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"data": fiber.Map{"inserted": inserted, "requested": len(reqs)},
				"error": fiber.Map{
					"code":    fiber.StatusConflict,
					"message": "some devices were skipped due to duplicate device_id",
				},
			})
		}
		return mapServiceError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"data": fiber.Map{"inserted": inserted, "requested": len(reqs)},
	})
}

// List handles GET /devices with filtering, sorting and pagination.
func (h *DeviceHandler) List(c *fiber.Ctx) error {
	params, err := parseListParams(c)
	if err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, err.Error())
	}

	devices, total, err := h.svc.List(c.UserContext(), params)
	if err != nil {
		return mapServiceError(c, err)
	}
	return httpx.List(c, devices, httpx.Pagination{
		Total:  total,
		Limit:  params.Limit,
		Offset: params.Offset,
	})
}

// GetByID handles GET /devices/:id.
func (h *DeviceHandler) GetByID(c *fiber.Ctx) error {
	d, err := h.svc.GetByID(c.UserContext(), c.Params("id"))
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"data": d})
}

// Update handles PUT /devices/:id.
func (h *DeviceHandler) Update(c *fiber.Ctx) error {
	var req model.UpdateDeviceRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "invalid JSON body")
	}
	if err := validate.Struct(req); err != nil {
		return writeValidationError(c, err)
	}

	d, err := h.svc.Update(c.UserContext(), c.Params("id"), req)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"data": d})
}

// UpdateStatus handles PATCH /devices/:id/status.
func (h *DeviceHandler) UpdateStatus(c *fiber.Ctx) error {
	var req model.UpdateDeviceStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "invalid JSON body")
	}
	if err := validate.Struct(req); err != nil {
		return writeValidationError(c, err)
	}

	d, err := h.svc.UpdateStatus(c.UserContext(), c.Params("id"), req.Status)
	if err != nil {
		return mapServiceError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"data": d})
}

// Delete handles DELETE /devices/:id.
func (h *DeviceHandler) Delete(c *fiber.Ctx) error {
	if err := h.svc.Delete(c.UserContext(), c.Params("id")); err != nil {
		return mapServiceError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// parseListParams reads and validates the query parameters for the list
// endpoint. Unknown filter values are rejected so callers cannot smuggle
// arbitrary data into the query.
func parseListParams(c *fiber.Ctx) (service.ListParams, error) {
	p := service.ListParams{
		Limit:     defaultLimit,
		SortField: "created_at",
		SortOrder: repository.SortDesc,
	}

	if v := c.Query("status"); v != "" {
		status := model.DeviceStatus(v)
		if !status.Valid() {
			return p, errors.New("invalid status filter")
		}
		p.Status = &status
	}
	if v := c.Query("type"); v != "" {
		dt := model.DeviceType(v)
		if !dt.Valid() {
			return p, errors.New("invalid type filter")
		}
		p.Type = &dt
	}
	if v := c.Query("group_id"); v != "" {
		p.GroupID = v
	}
	if v := c.Query("enabled"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return p, errors.New("enabled must be true or false")
		}
		p.Enabled = &b
	}
	if v := c.Query("tags"); v != "" {
		for _, t := range strings.Split(v, ",") {
			if t = strings.TrimSpace(t); t != "" {
				p.Tags = append(p.Tags, t)
			}
		}
	}
	if v := strings.TrimSpace(c.Query("search")); v != "" {
		if len(v) > 128 {
			return p, errors.New("search query is too long")
		}
		p.Search = v
	}

	if v := c.Query("sort"); v != "" {
		field, order := v, repository.SortDesc
		if strings.HasPrefix(v, "-") {
			field = strings.TrimPrefix(v, "-")
		} else {
			order = repository.SortAsc
		}
		p.SortField = field
		p.SortOrder = order
	}

	if v := c.Query("limit"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 1 {
			return p, errors.New("limit must be a positive integer")
		}
		if n > maxLimit {
			n = maxLimit
		}
		p.Limit = n
	}
	if v := c.Query("offset"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			return p, errors.New("offset must be a non-negative integer")
		}
		p.Offset = n
	}

	return p, nil
}

// writeValidationError renders a validate.FieldErrors as a 422 envelope, or a
// generic 422 for any other validation error.
func writeValidationError(c *fiber.Ctx, err error) error {
	var fe validate.FieldErrors
	if errors.As(err, &fe) {
		return httpx.ValidationError(c, fe)
	}
	return httpx.Error(c, fiber.StatusUnprocessableEntity, err.Error())
}

// mapServiceError maps a service-layer error to the appropriate HTTP response.
func mapServiceError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrNotFound):
		return httpx.Error(c, fiber.StatusNotFound, "device not found")
	case errors.Is(err, service.ErrConflict):
		return httpx.Error(c, fiber.StatusConflict, "a device with this device_id already exists")
	case errors.Is(err, service.ErrInvalidInput):
		return httpx.Error(c, fiber.StatusBadRequest, err.Error())
	default:
		// Unknown error: surface as 500 without leaking internals.
		return httpx.Error(c, fiber.StatusInternalServerError, "internal server error")
	}
}
