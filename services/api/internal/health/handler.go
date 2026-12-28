package health

import (
	"context"
	"net"
	"net/url"
	"time"

	"github.com/gofiber/fiber/v2"
)

// DependencyChecker probes a configured dependency endpoint without leaking credentials.
type DependencyChecker func(ctx context.Context) error

// Handler serves liveness and readiness endpoints for the Core API.
type Handler struct {
	checks map[string]DependencyChecker
}

// NewHandler builds a health Handler from named dependency probes.
func NewHandler(checks map[string]DependencyChecker) *Handler {
	return &Handler{checks: checks}
}

// Liveness handles GET /health without exposing secrets or internal host metadata.
func (h *Handler) Liveness(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":  "ok",
		"service": "monetra-api",
	})
}

// Readiness handles GET /ready and reports dependency status accurately.
func (h *Handler) Readiness(c *fiber.Ctx) error {
	if len(h.checks) == 0 {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  "ready",
			"service": "monetra-api",
			"checks":  map[string]string{},
		})
	}

	ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
	defer cancel()

	results := make(map[string]string, len(h.checks))
	allReady := true
	for name, check := range h.checks {
		if err := check(ctx); err != nil {
			results[name] = "unavailable"
			allReady = false
		} else {
			results[name] = "ok"
		}
	}

	statusCode := fiber.StatusOK
	overall := "ready"
	if !allReady {
		statusCode = fiber.StatusServiceUnavailable
		overall = "not_ready"
	}

	return c.Status(statusCode).JSON(fiber.Map{
		"status":  overall,
		"service": "monetra-api",
		"checks":  results,
	})
}

// TCPCheckFromURL creates a DependencyChecker that verifies TCP reachability of a URL's host:port.
func TCPCheckFromURL(rawURL string, defaultPort string) DependencyChecker {
	return func(ctx context.Context) error {
		parsed, err := url.Parse(rawURL)
		if err != nil || parsed.Host == "" {
			return fiber.ErrServiceUnavailable
		}
		host := parsed.Host
		if _, _, err := net.SplitHostPort(host); err != nil {
			host = net.JoinHostPort(parsed.Hostname(), defaultPort)
		}
		dialer := net.Dialer{Timeout: 1500 * time.Millisecond}
		conn, err := dialer.DialContext(ctx, "tcp", host)
		if err != nil {
			return err
		}
		_ = conn.Close()
		return nil
	}
}
