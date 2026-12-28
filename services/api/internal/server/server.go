package server

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"

	"github.com/ZidanArdi/monetra/services/api/internal/auth/delivery"
	"github.com/ZidanArdi/monetra/services/api/internal/auth/security"
	"github.com/ZidanArdi/monetra/services/api/internal/config"
	"github.com/ZidanArdi/monetra/services/api/internal/health"
)

// AuthWiring groups optional authentication routes and middleware for server construction.
type AuthWiring struct {
	Handler *delivery.Handler
	JWT     *security.JWTManager
}

// New constructs and configures the Fiber HTTP server with security and observability middleware.
func New(cfg config.Config, logger *slog.Logger, checks map[string]health.DependencyChecker, auth *AuthWiring) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:               "MONETRA Core API",
		DisableStartupMessage: true,
		ReadTimeout:           cfg.ReadTimeout,
		WriteTimeout:          cfg.WriteTimeout,
		ErrorHandler:          centralErrorHandler(cfg, logger),
	})

	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(helmet.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSAllowedOrigins,
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization,X-Request-ID",
	}))
	app.Use(structuredLogger(logger))

	h := health.NewHandler(checks)
	app.Get("/health", h.Liveness)
	app.Get("/ready", h.Readiness)

	if auth != nil && auth.Handler != nil && auth.JWT != nil {
		v1 := app.Group("/api/v1")

		authGroup := v1.Group("/auth", delivery.NewAuthRateLimiter(cfg.AuthRateLimitMax, cfg.AuthRateLimitWindow))
		authGroup.Post("/register", auth.Handler.Register)
		authGroup.Post("/login", auth.Handler.Login)
		authGroup.Post("/refresh", auth.Handler.Refresh)
		authGroup.Post("/logout", auth.Handler.Logout)

		usersGroup := v1.Group("/users", delivery.AuthMiddleware(auth.JWT))
		usersGroup.Get("/me", auth.Handler.Me)
	}

	return app
}

func structuredLogger(logger *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()
		reqID, _ := c.Locals("requestid").(string)
		logger.Info("http_request",
			"request_id", reqID,
			"method", c.Method(),
			"path", c.Path(),
			"status", c.Response().StatusCode(),
		)
		return err
	}
}

func centralErrorHandler(cfg config.Config, logger *slog.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError
		msg := "internal server error"

		var fiberErr *fiber.Error
		if errors.As(err, &fiberErr) {
			code = fiberErr.Code
			msg = fiberErr.Message
		} else if !cfg.IsProduction() && err != nil {
			msg = err.Error()
		}

		reqID, _ := c.Locals("requestid").(string)
		logger.Error("http_error",
			"request_id", reqID,
			"status", code,
			"path", c.Path(),
		)

		return c.Status(code).JSON(fiber.Map{
			"error":      msg,
			"request_id": reqID,
		})
	}
}
