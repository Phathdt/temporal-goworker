package api

import (
	"temporal-goworker/middleware"
	checkoutdto "temporal-goworker/modules/checkout/application/dto"
	checkoutinterfaces "temporal-goworker/modules/checkout/domain/interfaces"
	"temporal-goworker/modules/checkout/domain/entities"
	ordersdto "temporal-goworker/modules/orders/application/dto"
	ordersinterfaces "temporal-goworker/modules/orders/domain/interfaces"
	refundsdto "temporal-goworker/modules/refunds/application/dto"
	refundsinterfaces "temporal-goworker/modules/refunds/domain/interfaces"
	shipmentsdto "temporal-goworker/modules/shipments/application/dto"
	shipmentsinterfaces "temporal-goworker/modules/shipments/domain/interfaces"
	"temporal-goworker/pkg/logger"
	"temporal-goworker/pkg/validator"

	"github.com/gofiber/fiber/v2"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type Handler struct {
	log           logger.Logger
	orders        ordersinterfaces.OrderService
	refunds       refundsinterfaces.RefundService
	shipments     shipmentsinterfaces.ShipmentService
	checkout      checkoutinterfaces.CheckoutService
	idempotency   checkoutinterfaces.IdempotencyStore
	webhookSecret string
}

func NewHandler(
	log logger.Logger,
	orders ordersinterfaces.OrderService,
	refunds refundsinterfaces.RefundService,
	shipments shipmentsinterfaces.ShipmentService,
	checkout checkoutinterfaces.CheckoutService,
	idempotency checkoutinterfaces.IdempotencyStore,
	webhookSecret string,
) *Handler {
	return &Handler{
		log:           log,
		orders:        orders,
		refunds:       refunds,
		shipments:     shipments,
		checkout:      checkout,
		idempotency:   idempotency,
		webhookSecret: webhookSecret,
	}
}

func (h *Handler) RegisterRoutes(app *fiber.App) {
	v1 := app.Group("/api/v1")
	// existing order routes
	v1.Post("/orders", h.createOrder)
	v1.Get("/orders/:order_id", h.getOrder)
	v1.Post("/orders/:order_id/refund", h.refundOrder)
	v1.Post("/orders/:order_id/ship", h.shipOrder)
	// checkout routes
	v1.Post("/checkout", h.startCheckout)
	v1.Get("/checkout/:order_id", h.getCheckout)
	v1.Post("/checkout/:order_id/deliver", h.signalDelivery)
	// webhook routes
	v1.Post("/webhooks/payment", h.handlePaymentWebhook)
}

// tagSpan attaches request_id to the active OTel span so it is visible in Grafana Tempo.
func tagSpan(c *fiber.Ctx) {
	reqID, _ := c.Locals(middleware.RequestIDKey).(string)
	if reqID == "" {
		return
	}
	trace.SpanFromContext(c.UserContext()).SetAttributes(
		attribute.String("request_id", reqID),
	)
}

// createOrder triggers an OrderWorkflow for the given input.
func (h *Handler) createOrder(c *fiber.Ctx) error {
	tagSpan(c)

	var req ordersdto.CreateOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	if err := validator.Validate(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	we, err := h.orders.CreateOrder(c.UserContext(), req.OrderID, req.UserID, req.ProductID, req.Amount)
	if err != nil {
		h.log.Error("failed to create order", "order_id", req.OrderID, "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	h.log.Info("order created", "order_id", req.OrderID, "workflow_id", we.GetID())
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"workflow_id": we.GetID(),
		"run_id":      we.GetRunID(),
		"order_id":    req.OrderID,
		"status":      "processing",
	})
}

// getOrder returns workflow status and DB record for a given order.
func (h *Handler) getOrder(c *fiber.Ctx) error {
	tagSpan(c)

	orderID := c.Params("order_id")
	result, err := h.orders.GetOrder(c.UserContext(), orderID)
	if err != nil {
		h.log.Warn("order not found", "order_id", orderID, "error", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "order not found"})
	}

	return c.JSON(result)
}

// refundOrder triggers a RefundWorkflow for the given order.
func (h *Handler) refundOrder(c *fiber.Ctx) error {
	tagSpan(c)

	var req refundsdto.CreateRefundRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	req.OrderID = c.Params("order_id")
	if err := validator.Validate(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	we, err := h.refunds.CreateRefund(c.UserContext(), req.OrderID, req.UserID, req.Reason, req.Amount)
	if err != nil {
		h.log.Error("failed to create refund", "order_id", req.OrderID, "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	h.log.Info("refund created", "order_id", req.OrderID, "workflow_id", we.GetID())
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"workflow_id": we.GetID(),
		"run_id":      we.GetRunID(),
		"order_id":    req.OrderID,
		"status":      "processing",
	})
}

// shipOrder triggers a ShipmentWorkflow for the given order.
func (h *Handler) shipOrder(c *fiber.Ctx) error {
	tagSpan(c)

	var req shipmentsdto.CreateShipmentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	req.OrderID = c.Params("order_id")
	if err := validator.Validate(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	we, err := h.shipments.CreateShipment(c.UserContext(), req.OrderID, req.UserID, req.Address)
	if err != nil {
		h.log.Error("failed to create shipment", "order_id", req.OrderID, "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	h.log.Info("shipment created", "order_id", req.OrderID, "workflow_id", we.GetID())
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"workflow_id": we.GetID(),
		"run_id":      we.GetRunID(),
		"order_id":    req.OrderID,
		"status":      "processing",
	})
}

// startCheckout starts a CheckoutWorkflow for the given order.
func (h *Handler) startCheckout(c *fiber.Ctx) error {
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

// getCheckout returns workflow status and DB record for a checkout.
func (h *Handler) getCheckout(c *fiber.Ctx) error {
	tagSpan(c)

	orderID := c.Params("order_id")
	result, err := h.checkout.GetCheckout(c.UserContext(), orderID)
	if err != nil {
		h.log.Warn("checkout not found", "order_id", orderID, "error", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "checkout not found"})
	}

	return c.JSON(result)
}

// signalDelivery sends the delivery-confirmed signal to a running CheckoutWorkflow (dev/test helper).
func (h *Handler) signalDelivery(c *fiber.Ctx) error {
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
