package api

import (
	ordersinterfaces "temporal-goworker/modules/orders/domain/interfaces"
	ordersdto "temporal-goworker/modules/orders/application/dto"
	"temporal-goworker/pkg/logger"
	"temporal-goworker/pkg/validator"

	"github.com/gofiber/fiber/v2"
)

type OrdersHandler struct {
	log    logger.Logger
	orders ordersinterfaces.OrderService
}

func NewOrdersHandler(log logger.Logger, orders ordersinterfaces.OrderService) *OrdersHandler {
	return &OrdersHandler{log: log, orders: orders}
}

func (h *OrdersHandler) RegisterRoutes(app *fiber.App) {
	v1 := app.Group("/api/v1")
	v1.Post("/orders", h.createOrder)
	v1.Get("/orders/:order_id", h.getOrder)
}

func (h *OrdersHandler) createOrder(c *fiber.Ctx) error {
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

func (h *OrdersHandler) getOrder(c *fiber.Ctx) error {
	tagSpan(c)

	orderID := c.Params("order_id")
	result, err := h.orders.GetOrder(c.UserContext(), orderID)
	if err != nil {
		h.log.Warn("order not found", "order_id", orderID, "error", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "order not found"})
	}

	return c.JSON(result)
}
