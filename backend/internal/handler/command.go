package handler

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/kangana1024/showkhun-workshop/backend/internal/httpx"
	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/service"
	"github.com/kangana1024/showkhun-workshop/backend/internal/validate"

	"github.com/gofiber/fiber/v2"
)

// CommandPublisher publishes a command payload to a device over the transport
// (MQTT). It is the seam to the MQTT client.
type CommandPublisher interface {
	Publish(deviceID string, payload []byte) error
}

// DeviceResolver resolves a device by id so commands can only target registered
// devices. It is satisfied by the device service.
type DeviceResolver interface {
	GetByID(ctx context.Context, id string) (*model.Device, error)
}

// CommandRequest is the payload for issuing a device command.
type CommandRequest struct {
	Action  string         `json:"action"  validate:"required,min=1,max=64,alphanumdash"`
	Payload map[string]any `json:"payload" validate:"omitempty"`
}

// CommandHandler serves the device command endpoint.
type CommandHandler struct {
	devices   DeviceResolver
	publisher CommandPublisher
}

// NewCommandHandler constructs a CommandHandler.
func NewCommandHandler(devices DeviceResolver, publisher CommandPublisher) *CommandHandler {
	return &CommandHandler{devices: devices, publisher: publisher}
}

// Register mounts the command route under the devices group.
func (h *CommandHandler) Register(r fiber.Router) {
	r.Post("/devices/:id/commands", h.Publish)
}

// Publish handles POST /devices/:id/commands. It verifies the device exists,
// then publishes the command to that device's command topic.
func (h *CommandHandler) Publish(c *fiber.Ctx) error {
	var req CommandRequest
	if err := c.BodyParser(&req); err != nil {
		return httpx.Error(c, fiber.StatusBadRequest, "invalid JSON body")
	}
	if err := validate.Struct(req); err != nil {
		return writeValidationError(c, err)
	}

	dev, err := h.devices.GetByID(c.UserContext(), c.Params("id"))
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			return httpx.Error(c, fiber.StatusNotFound, "device not found")
		case errors.Is(err, service.ErrInvalidInput):
			return httpx.Error(c, fiber.StatusBadRequest, err.Error())
		default:
			return httpx.Error(c, fiber.StatusInternalServerError, "internal server error")
		}
	}

	payload, err := json.Marshal(fiber.Map{
		"action":  req.Action,
		"payload": req.Payload,
	})
	if err != nil {
		return httpx.Error(c, fiber.StatusInternalServerError, "failed to encode command")
	}

	if err := h.publisher.Publish(dev.DeviceID, payload); err != nil {
		return httpx.Error(c, fiber.StatusBadGateway, "failed to publish command to device")
	}
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"data": fiber.Map{"device_id": dev.DeviceID, "action": req.Action, "status": "published"},
	})
}
