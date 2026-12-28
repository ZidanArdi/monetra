package delivery

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/google/uuid"

	"github.com/ZidanArdi/monetra/services/api/internal/auth/security"
)

const ContextUserIDKey = "auth_user_id"

// AuthMiddleware validates the Bearer access token and sets the verified user UUID in locals.
func AuthMiddleware(jwtMgr *security.JWTManager) fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := strings.TrimSpace(c.Get("Authorization"))
		if !strings.HasPrefix(header, "Bearer ") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "authentication required",
			})
		}

		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if token == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "authentication required",
			})
		}

		userID, err := jwtMgr.ValidateAccessToken(token)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "invalid or expired token",
			})
		}

		c.Locals(ContextUserIDKey, userID)
		return c.Next()
	}
}

// UserIDFromContext extracts the verified user UUID from Fiber locals.
func UserIDFromContext(c *fiber.Ctx) (uuid.UUID, bool) {
	val, ok := c.Locals(ContextUserIDKey).(uuid.UUID)
	if !ok || val == uuid.Nil {
		return uuid.Nil, false
	}
	return val, true
}

// NewAuthRateLimiter limits repeated requests to authentication endpoints.
func NewAuthRateLimiter(maxRequests int, window time.Duration) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        maxRequests,
		Expiration: window,
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "too many authentication attempts, please try again later",
			})
		},
	})
}
