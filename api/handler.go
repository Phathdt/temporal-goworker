package api

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/phathdt/temporal-goworker/middleware"
	"github.com/phathdt/temporal-goworker/order"
	"github.com/phathdt/temporal-goworker/pkg/logger"
	"github.com/phathdt/temporal-goworker/pkg/validator"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.temporal.io/sdk/client"
)

type Handler struct {
	temporal client.Client
	log      logger.Logger
}

func NewHandler(temporalClient client.Client, log logger.Logger) *Handler {
	return &Handler{temporal: temporalClient, log: log}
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

func (h *Handler) RegisterRoutes(app *fiber.App) {
	v1 := app.Group("/api/v1")
	v1.Post("/orders", h.createOrder)
	v1.Get("/orders/:order_id", h.getOrder)
	v1.Post("/orders/:order_id/refund", h.refundOrder)
	v1.Post("/orders/:order_id/ship", h.shipOrder)
}

// createOrder triggers an OrderWorkflow for the given input.
func (h *Handler) createOrder(c *fiber.Ctx) error {
	tagSpan(c)
	var input order.OrderInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if err := validator.Validate(input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	we, err := h.temporal.ExecuteWorkflow(
		c.UserContext(),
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

// refundOrder triggers a RefundWorkflow for the given order.
func (h *Handler) refundOrder(c *fiber.Ctx) error {
	tagSpan(c)

	var input order.RefundInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	input.OrderID = c.Params("order_id")

	if err := validator.Validate(input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	we, err := h.temporal.ExecuteWorkflow(
		c.UserContext(),
		client.StartWorkflowOptions{
			ID:        fmt.Sprintf("refund-%s", input.OrderID),
			TaskQueue: order.TaskQueue,
		},
		order.RefundWorkflow,
		input,
	)
	if err != nil {
		h.log.Error("failed to trigger refund workflow", "order_id", input.OrderID, "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	h.log.Info("refund workflow started", "order_id", input.OrderID, "workflow_id", we.GetID())
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"workflow_id": we.GetID(),
		"run_id":      we.GetRunID(),
		"order_id":    input.OrderID,
		"status":      "processing",
	})
}

// shipOrder triggers a ShipmentWorkflow for the given order.
func (h *Handler) shipOrder(c *fiber.Ctx) error {
	tagSpan(c)

	var input order.ShipmentInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	input.OrderID = c.Params("order_id")

	if err := validator.Validate(input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	we, err := h.temporal.ExecuteWorkflow(
		c.UserContext(),
		client.StartWorkflowOptions{
			ID:        fmt.Sprintf("shipment-%s", input.OrderID),
			TaskQueue: order.TaskQueue,
		},
		order.ShipmentWorkflow,
		input,
	)
	if err != nil {
		h.log.Error("failed to trigger shipment workflow", "order_id", input.OrderID, "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	h.log.Info("shipment workflow started", "order_id", input.OrderID, "workflow_id", we.GetID())
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"workflow_id": we.GetID(),
		"run_id":      we.GetRunID(),
		"order_id":    input.OrderID,
		"status":      "processing",
	})
}
func (h *Handler) getOrder(c *fiber.Ctx) error {
	tagSpan(c)
	orderID := c.Params("order_id")
	workflowID := fmt.Sprintf("order-%s", orderID)

	// Describe to get execution metadata
	resp, err := h.temporal.DescribeWorkflowExecution(c.UserContext(), workflowID, "")
	if err != nil {
		h.log.Warn("order not found", "order_id", orderID, "error", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "order not found"})
	}

	info := resp.GetWorkflowExecutionInfo()
	status := info.GetStatus().String()
	runID := info.GetExecution().GetRunId()

	response := fiber.Map{
		"order_id":    orderID,
		"workflow_id": workflowID,
		"run_id":      runID,
		"status":      status,
	}

	// If workflow completed, fetch the actual result from Temporal
	if info.GetStatus().String() == "Completed" {
		run := h.temporal.GetWorkflow(c.UserContext(), workflowID, runID)
		var result order.OrderResult
		if err := run.Get(c.UserContext(), &result); err != nil {
			h.log.Warn("failed to fetch workflow result", "order_id", orderID, "error", err)
		} else {
			response["result"] = result
		}
	}

	return c.JSON(response)
}
