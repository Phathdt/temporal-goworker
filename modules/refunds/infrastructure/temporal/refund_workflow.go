package temporal

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const TaskQueue = "refund-task-queue"

type RefundInput struct {
	OrderID string  `json:"order_id" validate:"required"`
	UserID  string  `json:"user_id"  validate:"required"`
	Amount  float64 `json:"amount"   validate:"required,gt=0"`
	Reason  string  `json:"reason"`
}

type RefundResult struct {
	OrderID  string `json:"order_id"`
	RefundID string `json:"refund_id"`
	Status   string `json:"status"`
}

func RefundWorkflow(ctx workflow.Context, input RefundInput) (*RefundResult, error) {
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 3, InitialInterval: time.Second},
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	if err := workflow.ExecuteActivity(ctx, ValidateRefund, input).Get(ctx, nil); err != nil {
		return nil, err
	}
	if err := workflow.ExecuteActivity(ctx, ProcessRefund, input).Get(ctx, nil); err != nil {
		return nil, err
	}
	if err := workflow.ExecuteActivity(ctx, NotifyRefund, input).Get(ctx, nil); err != nil {
		return nil, err
	}

	return &RefundResult{
		OrderID:  input.OrderID,
		RefundID: "refund-" + input.OrderID,
		Status:   "refunded",
	}, nil
}
