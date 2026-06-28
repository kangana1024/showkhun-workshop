package handler

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/kangana1024/showkhun-workshop/backend/internal/httpx"
	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/service"
	"github.com/kangana1024/showkhun-workshop/backend/internal/validate"

	"github.com/gofiber/fiber/v2"
)

// AlertRuleService is the subset of the alert-rule service the handler depends on.
type AlertRuleService interface {
	Create(ctx context.Context, req model.CreateAlertRuleRequest) (*model.AlertRule, error)
	GetByID(ctx context.Context, id string) (*model.AlertRule, error)
	List(ctx context.Context, p service.AlertRuleListParams) ([]model.AlertRule, int64, error)
	Update(ctx context.Context, id string, req model.UpdateAlertRuleRequest) (*model.AlertRule, error)
	Delete(ctx context.Context, id string) error
}

// AlertHandler serves the /alert-rules routes.
type AlertHandler struct {
	svc AlertRuleService
}

// NewAlertHandler constructs an AlertHandler.
func NewAlertHandler(svc AlertRuleService) *AlertHandler {
	return &AlertHandler{svc: svc}
}

// Register mounts the alert-rule routes onto the given router.
func (h *AlertHandler) Register(r fiber.Router) {
	g := r.Group("/alert-rules")
	g.Post("/", h.Create)
	g.Get("/", h.List)
	g.Get("/:id", h.GetByID)
	g.Put("/:id", h.Update)
	g.Delete("/:id", h.Delete)
}

// Create handles POST /alert-rules.
func (h *AlertHandler) Create(c *fiber.Ctx) error {
	var req model.CreateAlertRuleRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "invalid JSON body")
	}
	if err := validate.Struct(req); err != nil {
		return writeValidationError(c, err)
	}
	rule, err := h.svc.Create(c.UserContext(), req)
	if err != nil {
		return mapAlertError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": rule})
}

// List handles GET /alert-rules with optional filters and pagination.
func (h *AlertHandler) List(c *fiber.Ctx) error {
	p := service.AlertRuleListParams{Limit: defaultLimit}

	if v := c.Query("enabled"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return httpx.Error(c, fiber.StatusBadRequest, "enabled must be true or false")
		}
		p.Enabled = &b
	}
	if v := c.Query("type"); v != "" {
		t := model.AlertRuleType(v)
		if !t.Valid() {
			return httpx.Error(c, fiber.StatusBadRequest, "invalid type filter")
		}
		p.Type = &t
	}
	if v := strings.TrimSpace(c.Query("device_id")); v != "" {
		if len(v) > 128 {
			return httpx.Error(c, fiber.StatusBadRequest, "device_id filter is too long")
		}
		p.DeviceID = v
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

	rules, total, err := h.svc.List(c.UserContext(), p)
	if err != nil {
		return mapAlertError(c, err)
	}
	return httpx.List(c, rules, httpx.Pagination{Total: total, Limit: p.Limit, Offset: p.Offset})
}

// GetByID handles GET /alert-rules/:id.
func (h *AlertHandler) GetByID(c *fiber.Ctx) error {
	rule, err := h.svc.GetByID(c.UserContext(), c.Params("id"))
	if err != nil {
		return mapAlertError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"data": rule})
}

// Update handles PUT /alert-rules/:id.
func (h *AlertHandler) Update(c *fiber.Ctx) error {
	var req model.UpdateAlertRuleRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "invalid JSON body")
	}
	if err := validate.Struct(req); err != nil {
		return writeValidationError(c, err)
	}
	rule, err := h.svc.Update(c.UserContext(), c.Params("id"), req)
	if err != nil {
		return mapAlertError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"data": rule})
}

// Delete handles DELETE /alert-rules/:id.
func (h *AlertHandler) Delete(c *fiber.Ctx) error {
	if err := h.svc.Delete(c.UserContext(), c.Params("id")); err != nil {
		return mapAlertError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// mapAlertError maps alert-service errors to HTTP responses.
func mapAlertError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrNotFound):
		return httpx.Error(c, fiber.StatusNotFound, "alert rule not found")
	case errors.Is(err, service.ErrInvalidInput):
		return httpx.Error(c, fiber.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrConflict):
		return httpx.Error(c, fiber.StatusConflict, "alert rule already exists")
	default:
		return httpx.Error(c, fiber.StatusInternalServerError, "internal server error")
	}
}
