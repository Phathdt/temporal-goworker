package api

import (
	shipmentsinterfaces "temporal-goworker/modules/shipments/domain/interfaces"
	shipmentsdto "temporal-goworker/modules/shipments/application/dto"
	"temporal-goworker/pkg/logger"
	"temporal-goworker/pkg/validator"

	"github.com/gofiber/fiber/v2"
)

type ShipmentsHandler struct {
	log       logger.Logger
	shipments shipmentsinterfaces.ShipmentService
}

func NewShipmentsHandler(log logger.Logger, shipments shipmentsinterfaces.ShipmentService) *ShipmentsHandler {
	return &ShipmentsHandler{log: log, shipments: shipments}
}

func (h *ShipmentsHandler) RegisterRoutes(app *fiber.App) {
	v1 := app.Group("/api/v1")
	v1.Post("/orders/:order_id/ship", h.shipOrder)
}

func (h *ShipmentsHandler) shipOrder(c *fiber.Ctx) error {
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
