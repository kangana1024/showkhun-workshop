// Package server wires together the Fiber application: middleware, error
// handling and route registration.
package server

import (
	"errors"

	"github.com/kangana1024/showkhun-workshop/backend/internal/auth"
	"github.com/kangana1024/showkhun-workshop/backend/internal/config"
	"github.com/kangana1024/showkhun-workshop/backend/internal/database"
	"github.com/kangana1024/showkhun-workshop/backend/internal/handler"
	"github.com/kangana1024/showkhun-workshop/backend/internal/health"
	appmw "github.com/kangana1024/showkhun-workshop/backend/internal/middleware"
	"github.com/kangana1024/showkhun-workshop/backend/internal/model"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"go.uber.org/zap"
)

// Version is the API version string reported by the health endpoints.
const Version = "0.8.0"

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

	// Auth wiring. When AuthEnabled is true the API surface is guarded: every
	// route requires a valid access token, mutations (non-GET) require operator+
	// and the /users endpoints require admin. AuthHandler serves the public
	// register/login/refresh endpoints and the /auth/me + /users endpoints.
	AuthEnabled  bool
	TokenManager *auth.TokenManager
	AuthHandler  *handler.AuthHandler

	// AuthRateLimiters are the IP-keyed rate limiters mounted in front of the
	// public auth endpoints. The zero value (nil guards) applies no limit, which is
	// fine for tests and auth-disabled steps.
	AuthRateLimiters handler.AuthRateLimiters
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

	// Versioned API surface.
	v1 := app.Group("/api/v1")
	v1.Get("/ping", h.Ping)

	// Public auth endpoints (register/login/refresh) must sit OUTSIDE the auth
	// middleware so an unauthenticated client can obtain a token.
	if deps.AuthHandler != nil {
		deps.AuthHandler.RegisterPublic(v1, deps.AuthRateLimiters)
	}

	// protected is the router feature handlers mount onto. When auth is enabled it
	// is a sub-group guarded by authentication + method/role-based authorisation;
	// otherwise it is the plain v1 group (auth disabled, e.g. early workshop steps).
	protected := protectedRouter(v1, deps)

	if deps.AuthHandler != nil {
		// /auth/me requires only authentication; /users requires admin. Both live on
		// the protected subtree (so authentication has already run). The admin guard
		// is scoped to the /users group itself so it never leaks onto siblings.
		deps.AuthHandler.RegisterMe(protected)
		deps.AuthHandler.RegisterUsers(protected, adminGuard(deps))
	}

	if deps.DeviceService != nil {
		handler.NewDeviceHandler(deps.DeviceService).Register(protected)
	}
	if deps.SensorHandler != nil {
		deps.SensorHandler.Register(protected)
	}
	if deps.ReadingHandler != nil {
		deps.ReadingHandler.Register(protected)
	}
	if deps.AlertHandler != nil {
		deps.AlertHandler.Register(protected)
	}
	if deps.CommandHandler != nil {
		deps.CommandHandler.Register(protected)
	}
	if deps.WSHandler != nil {
		deps.WSHandler.Register(protected)
	}
}

// protectedRouter returns the router that feature handlers mount onto. With auth
// enabled it is a sub-group that, for every request, (1) verifies the Bearer
// access token and attaches the principal, then (2) enforces method-based RBAC:
// any state-changing request (non-GET) requires at least the operator role.
// Read-only GETs are allowed for any authenticated user (viewer+). All checks are
// server-side; the client's role is taken only from the signed token.
func protectedRouter(v1 fiber.Router, deps Dependencies) fiber.Router {
	if !deps.AuthEnabled || deps.TokenManager == nil {
		return v1
	}
	g := v1.Group("")
	g.Use(auth.Middleware(deps.TokenManager))
	g.Use(mutationGuard())
	return g
}

// mutationGuard requires the operator role (or higher) for any request that can
// change state. GET, HEAD and OPTIONS are read-only and pass through to be
// handled by the per-user authentication already applied upstream.
func mutationGuard() fiber.Handler {
	requireOperator := auth.RequireRole(model.UserRoleOperator)
	return func(c *fiber.Ctx) error {
		switch c.Method() {
		case fiber.MethodGet, fiber.MethodHead, fiber.MethodOptions:
			return c.Next()
		default:
			return requireOperator(c)
		}
	}
}

// adminGuard requires the admin role; used to gate the user-management routes.
func adminGuard(deps Dependencies) fiber.Handler {
	if !deps.AuthEnabled {
		// Auth disabled: nothing to guard.
		return func(c *fiber.Ctx) error { return c.Next() }
	}
	return auth.RequireRole(model.UserRoleAdmin)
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
