package services

import (
	"context"
	"fmt"

	"go.temporal.io/sdk/client"

	checkoutdomain "temporal-goworker/modules/checkout/domain"
	"temporal-goworker/modules/checkout/application/dto"
	"temporal-goworker/modules/checkout/domain/entities"
	"temporal-goworker/modules/checkout/domain/interfaces"
	checkouttemporal "temporal-goworker/modules/checkout/infrastructure/temporal"
	pkgotel "temporal-goworker/pkg/otel"
	pkgtemporal "temporal-goworker/pkg/temporal"
)

type checkoutService struct {
	repo     interfaces.CheckoutRepository
	temporal pkgtemporal.Client
}

// NewCheckoutService returns a CheckoutService wired to the given repo and Temporal client.
func NewCheckoutService(repo interfaces.CheckoutRepository, tc pkgtemporal.Client) interfaces.CheckoutService {
	return &checkoutService{repo: repo, temporal: tc}
}

func (s *checkoutService) StartCheckout(ctx context.Context, orderID, userID, productID string, amount float64) (client.WorkflowRun, error) {
	ctx, span := pkgotel.StartSpan(ctx, "CheckoutService.StartCheckout")
	defer span.End()

	// Persist pending record before starting the workflow
	if err := s.repo.Save(ctx, &entities.Checkout{
		OrderID:   orderID,
		UserID:    userID,
		ProductID: productID,
		Amount:    amount,
		Status:    "pending",
	}); err != nil {
		return nil, err
	}

	we, err := s.temporal.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        fmt.Sprintf("checkout-%s", orderID),
		TaskQueue: checkouttemporal.TaskQueue,
	}, checkouttemporal.CheckoutWorkflow, checkouttemporal.CheckoutInput{
		OrderID:   orderID,
		UserID:    userID,
		ProductID: productID,
		Amount:    amount,
	})
	if err != nil {
		return nil, err
	}

	// Update record to "reserved" with workflow metadata (fire-and-forget)
	_ = s.repo.Save(ctx, &entities.Checkout{
		OrderID:    orderID,
		UserID:     userID,
		ProductID:  productID,
		Amount:     amount,
		Status:     "reserved",
		WorkflowID: we.GetID(),
		RunID:      we.GetRunID(),
	})

	return we, nil
}

func (s *checkoutService) SignalDelivery(ctx context.Context, orderID string, info entities.DeliveryInfo) error {
	ctx, span := pkgotel.StartSpan(ctx, "CheckoutService.SignalDelivery")
	defer span.End()

	return s.temporal.SignalWorkflow(ctx,
		fmt.Sprintf("checkout-%s", orderID), "",
		checkouttemporal.DeliverySignal,
		checkouttemporal.DeliverySignalPayload{
			OrderID:        orderID,
			TrackingNumber: info.TrackingNumber,
		},
	)
}

func (s *checkoutService) SignalPayment(ctx context.Context, payload dto.PaymentWebhookRequest) error {
	ctx, span := pkgotel.StartSpan(ctx, "CheckoutService.SignalPayment")
	defer span.End()

	return s.temporal.SignalWorkflow(ctx,
		fmt.Sprintf("checkout-%s", payload.OrderID), "",
		checkouttemporal.PaymentReceivedSignal,
		checkouttemporal.PaymentSignalPayload{
			OrderID:       payload.OrderID,
			Amount:        payload.Amount,
			TransactionID: payload.TransactionID,
			Method:        payload.Method,
		},
	)
}

func (s *checkoutService) GetCheckout(ctx context.Context, orderID string) (map[string]any, error) {
	ctx, span := pkgotel.StartSpan(ctx, "CheckoutService.GetCheckout")
	defer span.End()

	workflowID := fmt.Sprintf("checkout-%s", orderID)
	rec, _ := s.repo.FindByOrderID(ctx, orderID)

	resp, err := s.temporal.DescribeWorkflowExecution(ctx, workflowID, "")
	if err != nil {
		return nil, checkoutdomain.ErrCheckoutNotFound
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
		result["user_id"] = rec.UserID
		result["product_id"] = rec.ProductID
		result["amount"] = rec.Amount
		result["checkout_status"] = rec.Status
	}

	if status == "Completed" {
		run := s.temporal.GetWorkflow(ctx, workflowID, runID)
		var wfResult checkouttemporal.CheckoutResult
		if err := run.Get(ctx, &wfResult); err == nil {
			result["result"] = wfResult
		}
	}

	return result, nil
}
