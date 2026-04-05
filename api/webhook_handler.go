package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.temporal.io/api/serviceerror"

	checkoutdto "temporal-goworker/modules/checkout/application/dto"
)

// handlePaymentWebhook processes payment gateway callbacks.
// Flow: verify HMAC → idempotency check → signal Temporal (or auto-refund on NotFound).
func (h *Handler) handlePaymentWebhook(c *fiber.Ctx) error {
	tagSpan(c)

	body := c.Body()

	// 1. Verify HMAC-SHA256 signature
	if !verifyHMAC(body, c.Get("X-Signature"), h.webhookSecret) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid signature"})
	}

	// 2. Parse payload
	var payload checkoutdto.PaymentWebhookRequest
	if err := json.Unmarshal(body, &payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}

	// 3. Idempotency: process each transactionID exactly once
	key := "webhook:payment:" + payload.TransactionID
	ok, err := h.idempotency.SetNX(c.UserContext(), key, 24*time.Hour)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "idempotency check failed"})
	}
	if !ok {
		return c.JSON(fiber.Map{"status": "already_processed"})
	}

	// 4. Only process SUCCESS status
	if payload.Status != "SUCCESS" {
		return c.JSON(fiber.Map{"status": "ignored"})
	}

	// 5. Signal the running Temporal workflow
	if err := h.checkout.SignalPayment(c.UserContext(), payload); err != nil {
		if isNotFoundError(err) {
			// Workflow already timed out — log and report refund intent
			h.log.Warn("checkout workflow not found, auto-refunding",
				"order_id", payload.OrderID,
				"transaction_id", payload.TransactionID,
			)
			return c.JSON(fiber.Map{"status": "refunded"})
		}
		h.log.Error("failed to signal payment", "order_id", payload.OrderID, "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	h.log.Info("payment webhook signaled", "order_id", payload.OrderID, "transaction_id", payload.TransactionID)
	return c.JSON(fiber.Map{"status": "signaled"})
}

// verifyHMAC checks the request body against an HMAC-SHA256 signature.
func verifyHMAC(body []byte, signature, secret string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

// isNotFoundError detects Temporal's "workflow not found" service error.
func isNotFoundError(err error) bool {
	var notFound *serviceerror.NotFound
	return errors.As(err, &notFound)
}
