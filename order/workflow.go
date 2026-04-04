package order

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const TaskQueue = "order-task-queue"

type OrderInput struct {
	OrderID   string  `json:"order_id"   validate:"required"`
	UserID    string  `json:"user_id"    validate:"required"`
	Amount    float64 `json:"amount"     validate:"required,gt=0"`
	ProductID string  `json:"product_id" validate:"required"`
}

type OrderResult struct {
	OrderID string `json:"order_id"`
	Status  string `json:"status"`
}

func OrderWorkflow(ctx workflow.Context, input OrderInput) (*OrderResult, error) {
	retryPolicy := &temporal.RetryPolicy{
		MaximumAttempts: 3,
		InitialInterval: time.Second,
	}

	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy:         retryPolicy,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	// Step 1: Validate payment
	if err := workflow.ExecuteActivity(ctx, ValidatePayment, input).Get(ctx, nil); err != nil {
		return nil, err
	}

	// Step 2: Reserve inventory
	if err := workflow.ExecuteActivity(ctx, ReserveInventory, input).Get(ctx, nil); err != nil {
		return nil, err
	}

	// Step 3: Charge — compensate with stock release on failure
	if err := workflow.ExecuteActivity(ctx, ChargePayment, input).Get(ctx, nil); err != nil {
		_ = workflow.ExecuteActivity(ctx, ReleaseInventory, input).Get(ctx, nil)
		return nil, err
	}

	// Step 4: Send confirmation
	if err := workflow.ExecuteActivity(ctx, SendConfirmation, input).Get(ctx, nil); err != nil {
		return nil, err
	}

	return &OrderResult{
		OrderID: input.OrderID,
		Status:  "completed",
	}, nil
}
