package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"go.opentelemetry.io/otel/trace"
)

// JSONResponseWrapper injects request_id, trace_id into every JSON response body
// and sets the traceparent response header for client-side trace correlation.
// Must be registered after RequestID middleware so the local value is already set.
func JSONResponseWrapper() fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()

		// Only wrap JSON responses (handles both "application/json" and "application/json; charset=utf-8")
		if !bytes.Contains(c.Response().Header.ContentType(), []byte("application/json")) {
			return err
		}

		reqID, _ := c.Locals(RequestIDKey).(string)

		// Extract OTel trace/span IDs from the active span
		spanCtx := trace.SpanFromContext(c.UserContext()).SpanContext()
		traceID := spanCtx.TraceID().String()
		spanID := spanCtx.SpanID().String()

		// Set traceparent response header so clients can correlate traces
		if spanCtx.IsValid() {
			c.Set("traceparent", fmt.Sprintf("00-%s-%s-01", traceID, spanID))
		}

		var body any
		if jsonErr := json.Unmarshal(c.Response().Body(), &body); jsonErr != nil {
			return err // leave non-JSON bodies untouched
		}

		envelope := map[string]any{
			"data":       body,
			"request_id": reqID,
		}
		if spanCtx.IsValid() {
			envelope["trace_id"] = traceID
		}

		wrapped, jsonErr := json.Marshal(envelope)
		if jsonErr != nil {
			return err
		}

		c.Response().SetBody(wrapped)
		return err
	}
}
