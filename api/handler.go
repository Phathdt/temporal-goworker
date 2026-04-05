package api

import (
	"temporal-goworker/middleware"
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
	log       logger.Logger
	orders    ordersinterfaces.OrderService
	refunds   refundsinterfaces.RefundService
	shipments shipmentsinterfaces.ShipmentService
}

func NewHandler(log logger.Logger, orders ordersinterfaces.OrderService, refunds refundsinterfaces.RefundService, shipments shipmentsinterfaces.ShipmentService) *Handler {
	return &Handler{log: log, orders: orders, refunds: refunds, shipments: shipments}
}

func (h *Handler) RegisterRoutes(app *fiber.App) {
	v1 := app.Group("/api/v1")
	v1.Post("/orders", h.createOrder)
	v1.Get("/orders/:order_id", h.getOrder)
	v1.Post("/orders/:order_id/refund", h.refundOrder)
	v1.Post("/orders/:order_id/ship", h.shipOrder)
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
