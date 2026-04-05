package api

import (
	refundsinterfaces "temporal-goworker/modules/refunds/domain/interfaces"
	refundsdto "temporal-goworker/modules/refunds/application/dto"
	"temporal-goworker/pkg/logger"
	"temporal-goworker/pkg/validator"

	"github.com/gofiber/fiber/v2"
)

type RefundsHandler struct {
	log     logger.Logger
	refunds refundsinterfaces.RefundService
}

func NewRefundsHandler(log logger.Logger, refunds refundsinterfaces.RefundService) *RefundsHandler {
	return &RefundsHandler{log: log, refunds: refunds}
}

func (h *RefundsHandler) RegisterRoutes(app *fiber.App) {
	v1 := app.Group("/api/v1")
	v1.Post("/orders/:order_id/refund", h.refundOrder)
}

func (h *RefundsHandler) refundOrder(c *fiber.Ctx) error {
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
