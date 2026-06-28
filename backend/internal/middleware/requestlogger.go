// Package middleware contains Fiber middleware used across the application.
package middleware

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

// ZapLogger returns a Fiber middleware that logs every request with structured
// fields using the provided zap logger. It records method, path, status, the
// request id (set by Fiber's requestid middleware) and the handling latency.
func ZapLogger(log *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Let the rest of the chain run first so we can capture the status.
		err := c.Next()

		// When a handler returns an error, Fiber's ErrorHandler runs after this
		// middleware unwinds, so the response status code is not set on the
		// context yet. Resolve the effective status from the error instead.
		status := c.Response().StatusCode()
		if err != nil {
			status = fiber.StatusInternalServerError
			var fe *fiber.Error
			if errors.As(err, &fe) {
				status = fe.Code
			}
		}

		fields := []zap.Field{
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", status),
			zap.String("ip", c.IP()),
			zap.String("request_id", c.GetRespHeader(fiber.HeaderXRequestID)),
			zap.Duration("latency", time.Since(start)),
		}
		if err != nil {
			fields = append(fields, zap.Error(err))
			log.Error("request failed", fields...)
			return err
		}

		log.Info("request handled", fields...)
		return nil
	}
}
