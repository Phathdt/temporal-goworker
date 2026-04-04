package api

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/phathdt/tempora-goworker/order"
	"github.com/phathdt/tempora-goworker/pkg/logger"
	"github.com/phathdt/tempora-goworker/pkg/validator"
	"go.temporal.io/sdk/client"
)

type Handler struct {
	temporal client.Client
	log      logger.Logger
}

func NewHandler(temporalClient client.Client, log logger.Logger) *Handler {
	return &Handler{temporal: temporalClient, log: log}
}

func (h *Handler) RegisterRoutes(app *fiber.App) {
	v1 := app.Group("/api/v1")
	v1.Post("/orders", h.createOrder)
	v1.Get("/orders/:order_id", h.getOrder)
}

// createOrder triggers an OrderWorkflow for the given input.
func (h *Handler) createOrder(c *fiber.Ctx) error {
	var input order.OrderInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if err := validator.Validate(input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	we, err := h.temporal.ExecuteWorkflow(
		c.Context(),
		client.StartWorkflowOptions{
			ID:        fmt.Sprintf("order-%s", input.OrderID),
			TaskQueue: order.TaskQueue,
		},
		order.OrderWorkflow,
		input,
	)
	if err != nil {
		h.log.Error("failed to trigger workflow", "order_id", input.OrderID, "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	h.log.Info("order workflow started", "order_id", input.OrderID, "workflow_id", we.GetID())
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"workflow_id": we.GetID(),
		"run_id":      we.GetRunID(),
		"order_id":    input.OrderID,
		"status":      "processing",
	})
}

// getOrder queries the workflow state for a given order ID.
func (h *Handler) getOrder(c *fiber.Ctx) error {
	orderID := c.Params("order_id")
	workflowID := fmt.Sprintf("order-%s", orderID)

	resp, err := h.temporal.DescribeWorkflowExecution(c.Context(), workflowID, "")
	if err != nil {
		h.log.Warn("order not found", "order_id", orderID, "error", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "order not found"})
	}

	info := resp.GetWorkflowExecutionInfo()
	return c.JSON(fiber.Map{
		"order_id":    orderID,
		"workflow_id": info.GetExecution().GetWorkflowId(),
		"run_id":      info.GetExecution().GetRunId(),
		"status":      info.GetStatus().String(),
	})
}
