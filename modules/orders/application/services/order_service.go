package services

import (
	"context"
	"fmt"

	"go.temporal.io/sdk/client"

	"temporal-goworker/modules/orders/domain/entities"
	"temporal-goworker/modules/orders/domain/interfaces"
	ordertemporal "temporal-goworker/modules/orders/infrastructure/temporal"
	pkgotel "temporal-goworker/pkg/otel"
	pkgtemporal "temporal-goworker/pkg/temporal"
)

type orderService struct {
	repo     interfaces.OrderRepository
	temporal pkgtemporal.Client
}

func NewOrderService(repo interfaces.OrderRepository, tc pkgtemporal.Client) interfaces.OrderService {
	return &orderService{repo: repo, temporal: tc}
}

func (s *orderService) CreateOrder(ctx context.Context, orderID, userID, productID string, amount float64) (client.WorkflowRun, error) {
	ctx, span := pkgotel.StartSpan(ctx, "OrderService.CreateOrder")
	defer span.End()

	if err := s.repo.Save(ctx, &entities.Order{
		OrderID:   orderID,
		UserID:    userID,
		Amount:    amount,
		ProductID: productID,
		Status:    "pending",
	}); err != nil {
		return nil, err
	}

	we, err := s.temporal.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        fmt.Sprintf("order-%s", orderID),
		TaskQueue: ordertemporal.TaskQueue,
	}, ordertemporal.OrderWorkflow, ordertemporal.OrderInput{
		OrderID:   orderID,
		UserID:    userID,
		Amount:    amount,
		ProductID: productID,
	})
	if err != nil {
		return nil, err
	}

	_ = s.repo.Save(ctx, &entities.Order{
		OrderID:    orderID,
		UserID:     userID,
		Amount:     amount,
		ProductID:  productID,
		Status:     "processing",
		WorkflowID: we.GetID(),
		RunID:      we.GetRunID(),
	})

	return we, nil
}

func (s *orderService) GetOrder(ctx context.Context, orderID string) (map[string]any, error) {
	ctx, span := pkgotel.StartSpan(ctx, "OrderService.GetOrder")
	defer span.End()

	workflowID := fmt.Sprintf("order-%s", orderID)
	rec, _ := s.repo.FindByID(ctx, orderID)

	resp, err := s.temporal.DescribeWorkflowExecution(ctx, workflowID, "")
	if err != nil {
		return nil, err
	}

	info := resp.GetWorkflowExecutionInfo()
	status := info.GetStatus().String()
	runID := info.GetExecution().GetRunId()

	result := map[string]any{
		"order_id":    orderID,
		"workflow_id": workflowID,
		"run_id":      runID,
		"status":      status,
	}
	if rec != nil {
		result["product_id"] = rec.ProductID
		result["amount"] = rec.Amount
	}

	if status == "Completed" {
		run := s.temporal.GetWorkflow(ctx, workflowID, runID)
		var wfResult ordertemporal.OrderResult
		if err := run.Get(ctx, &wfResult); err == nil {
			result["result"] = wfResult
		}
	}

	return result, nil
}
