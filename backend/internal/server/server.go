// Package server wires together the Fiber application: middleware, error
// handling and route registration.
package server

import (
	"errors"

	"github.com/kangana1024/showkhun-workshop/backend/internal/config"
	"github.com/kangana1024/showkhun-workshop/backend/internal/database"
	"github.com/kangana1024/showkhun-workshop/backend/internal/handler"
	"github.com/kangana1024/showkhun-workshop/backend/internal/health"
	appmw "github.com/kangana1024/showkhun-workshop/backend/internal/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"go.uber.org/zap"
)

// Version is the API version string reported by the health endpoints.
const Version = "0.7.0"

// Dependencies bundles the long-lived resources the HTTP layer needs. It is
// assembled in main and handed to New so wiring stays in one place.
type Dependencies struct {
	Mongo          *database.Mongo
	Influx         health.Checker
	MQTT           health.Checker
	DeviceService  handler.DeviceService
	SensorHandler  RouteRegistrar
	ReadingHandler RouteRegistrar
	AlertHandler   RouteRegistrar
	CommandHandler RouteRegistrar
	WSHandler      RouteRegistrar
}

// RouteRegistrar is anything that can mount its routes onto a router. It lets
// main construct fully-wired handlers (with their own dependencies, e.g. a rate
// limiter) and hand them to the server without the server knowing the details.
type RouteRegistrar interface {
	Register(r fiber.Router)
}

// New builds a fully configured Fiber application ready to be served.
func New(cfg *config.Config, log *zap.Logger, deps Dependencies) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "showkhun-iot-platform",
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		// DisableStartupMessage keeps logs clean; startup is logged via zap.
		DisableStartupMessage: true,
		ErrorHandler:          errorHandler(log),
	})

	// Global middleware. Order matters: recover first so panics anywhere down
	// the chain are converted to errors, then request id, then logging, then CORS.
	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(appmw.ZapLogger(log))
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSAllowOrigins,
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	registerRoutes(app, deps)
	return app
}

// registerRoutes mounts the health endpoints and the versioned API group.
func registerRoutes(app *fiber.App, deps Dependencies) {
	h := health.NewHandler("showkhun-iot-platform", Version)
	if deps.Mongo != nil {
		h.Register("mongodb", deps.Mongo)
	}
	if deps.Influx != nil {
		h.Register("influxdb", deps.Influx)
	}
	if deps.MQTT != nil {
		h.Register("mqtt", deps.MQTT)
	}

	// Liveness/readiness probe, intentionally outside the API version prefix.
	app.Get("/healthz", h.Healthz)

	// Versioned API surface. Feature handlers (sensors, auth, ...) are added
	// under this group in later workshop steps.
	v1 := app.Group("/api/v1")
	v1.Get("/ping", h.Ping)

	if deps.DeviceService != nil {
		handler.NewDeviceHandler(deps.DeviceService).Register(v1)
	}
	if deps.SensorHandler != nil {
		deps.SensorHandler.Register(v1)
	}
	if deps.ReadingHandler != nil {
		deps.ReadingHandler.Register(v1)
	}
	if deps.AlertHandler != nil {
		deps.AlertHandler.Register(v1)
	}
	if deps.CommandHandler != nil {
		deps.CommandHandler.Register(v1)
	}
	if deps.WSHandler != nil {
		deps.WSHandler.Register(v1)
	}
}

// errorHandler renders unhandled errors as a consistent JSON envelope and logs
// any 5xx responses for observability.
func errorHandler(log *zap.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError

		var fe *fiber.Error
		if errors.As(err, &fe) {
			code = fe.Code
		}

		if code >= fiber.StatusInternalServerError {
			log.Error("unhandled error",
				zap.Int("status", code),
				zap.String("path", c.Path()),
				zap.Error(err),
			)
		}

		return c.Status(code).JSON(fiber.Map{
			"error": fiber.Map{
				"code":    code,
				"message": err.Error(),
			},
		})
	}
}
