// Package httpx contains small HTTP helpers shared across handlers: a uniform
// JSON error envelope and pagination metadata. Keeping these in one place means
// every endpoint speaks the same wire format.
package httpx

import "github.com/gofiber/fiber/v2"

// errorBody is the canonical error envelope: {"error": {"code", "message", ...}}.
// It mirrors the shape produced by the Fiber ErrorHandler so clients only ever
// have to parse one error format.
type errorBody struct {
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// Error writes a JSON error envelope with the given status code and message.
func Error(c *fiber.Ctx, code int, message string) error {
	return c.Status(code).JSON(fiber.Map{
		"error": errorBody{Code: code, Message: message},
	})
}

// ValidationError writes a 422 error envelope carrying per-field messages.
func ValidationError(c *fiber.Ctx, fields map[string]string) error {
	return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
		"error": errorBody{
			Code:    fiber.StatusUnprocessableEntity,
			Message: "validation failed",
			Fields:  fields,
		},
	})
}

// Pagination is the metadata returned alongside a paginated list.
type Pagination struct {
	Total  int64 `json:"total"`
	Limit  int64 `json:"limit"`
	Offset int64 `json:"offset"`
}

// List wraps a slice of items together with pagination metadata in the
// envelope {"data": [...], "pagination": {...}}.
func List(c *fiber.Ctx, data any, p Pagination) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data":       data,
		"pagination": p,
	})
}
