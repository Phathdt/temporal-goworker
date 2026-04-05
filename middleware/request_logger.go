package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/phathdt/temporal-goworker/pkg/logger"
)

// RequestLogger returns a Fiber middleware that logs each HTTP request using the provided logger.
func RequestLogger(log logger.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Process request
		err := c.Next()

		// Collect response metadata
		status := c.Response().StatusCode()
		latency := time.Since(start)

		logFn := log.Info
		if status >= 500 {
			logFn = log.Error
		} else if status >= 400 {
			logFn = log.Warn
		}

		logFn("http request",
			"method", c.Method(),
			"path", c.Path(),
			"status", status,
			"latency", latency.String(),
			"ip", c.IP(),
			"request_id", c.Locals(RequestIDKey),
		)

		return err
	}
}
