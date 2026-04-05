package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	checkoutinterfaces "temporal-goworker/modules/checkout/domain/interfaces"
	checkoutdto "temporal-goworker/modules/checkout/application/dto"
	"temporal-goworker/modules/checkout/domain/entities"
	"temporal-goworker/pkg/logger"
	"temporal-goworker/pkg/validator"

	"github.com/gofiber/fiber/v2"
)

type CheckoutHandler struct {
	log           logger.Logger
	checkout      checkoutinterfaces.CheckoutService
	idempotency   checkoutinterfaces.IdempotencyStore
	webhookSecret string
}

func NewCheckoutHandler(
	log logger.Logger,
	checkout checkoutinterfaces.CheckoutService,
	idempotency checkoutinterfaces.IdempotencyStore,
	webhookSecret string,
) *CheckoutHandler {
	return &CheckoutHandler{
		log:           log,
		checkout:      checkout,
		idempotency:   idempotency,
		webhookSecret: webhookSecret,
	}
}

func (h *CheckoutHandler) RegisterRoutes(app *fiber.App) {
	v1 := app.Group("/api/v1")
	v1.Post("/checkout", h.startCheckout)
	v1.Get("/checkout/:order_id", h.getCheckout)
	v1.Post("/checkout/:order_id/deliver", h.signalDelivery)
	v1.Post("/webhooks/payment", h.handlePaymentWebhook)
}

func (h *CheckoutHandler) startCheckout(c *fiber.Ctx) error {
	tagSpan(c)

	var req checkoutdto.StartCheckoutRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	if err := validator.Validate(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	we, err := h.checkout.StartCheckout(c.UserContext(), req.OrderID, req.UserID, req.ProductID, req.Amount)
	if err != nil {
		h.log.Error("failed to start checkout", "order_id", req.OrderID, "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	h.log.Info("checkout started", "order_id", req.OrderID, "workflow_id", we.GetID())
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"workflow_id": we.GetID(),
		"run_id":      we.GetRunID(),
		"order_id":    req.OrderID,
		"status":      "reserved",
	})
}

func (h *CheckoutHandler) getCheckout(c *fiber.Ctx) error {
	tagSpan(c)

	orderID := c.Params("order_id")
	result, err := h.checkout.GetCheckout(c.UserContext(), orderID)
	if err != nil {
		h.log.Warn("checkout not found", "order_id", orderID, "error", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "checkout not found"})
	}

	return c.JSON(result)
}

func (h *CheckoutHandler) signalDelivery(c *fiber.Ctx) error {
	tagSpan(c)

	orderID := c.Params("order_id")
	trackingNumber := c.Query("tracking", "TRACK-"+orderID)

	if err := h.checkout.SignalDelivery(c.UserContext(), orderID, entities.DeliveryInfo{
		OrderID:        orderID,
		TrackingNumber: trackingNumber,
	}); err != nil {
		h.log.Error("failed to signal delivery", "order_id", orderID, "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	h.log.Info("delivery signaled", "order_id", orderID, "tracking", trackingNumber)
	return c.JSON(fiber.Map{"status": "signaled", "tracking_number": trackingNumber})
}

func (h *CheckoutHandler) handlePaymentWebhook(c *fiber.Ctx) error {
	tagSpan(c)

	body := c.Body()

	if !checkoutVerifyHMAC(body, c.Get("X-Signature"), h.webhookSecret) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid signature"})
	}

	var payload checkoutdto.PaymentWebhookRequest
	if err := json.Unmarshal(body, &payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}

	key := "webhook:payment:" + payload.TransactionID
	ok, err := h.idempotency.SetNX(c.UserContext(), key, 24*time.Hour)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "idempotency check failed"})
	}
	if !ok {
		return c.JSON(fiber.Map{"status": "already_processed"})
	}

	if payload.Status != "SUCCESS" {
		return c.JSON(fiber.Map{"status": "ignored"})
	}

	if err := h.checkout.SignalPayment(c.UserContext(), payload); err != nil {
		if isNotFoundError(err) {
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

// checkoutVerifyHMAC verifies HMAC-SHA256 for the checkout webhook handler.
// Named distinctly to avoid conflict with the monolith's verifyHMAC in webhook_handler.go.
func checkoutVerifyHMAC(body []byte, signature, secret string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}
