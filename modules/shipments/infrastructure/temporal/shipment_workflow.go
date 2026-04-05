package temporal

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const TaskQueue = "shipment-task-queue"

type ShipmentInput struct {
	OrderID string `json:"order_id" validate:"required"`
	UserID  string `json:"user_id"  validate:"required"`
	Address string `json:"address"  validate:"required"`
}

type ShipmentResult struct {
	OrderID    string `json:"order_id"`
	TrackingID string `json:"tracking_id"`
	Status     string `json:"status"`
}

func ShipmentWorkflow(ctx workflow.Context, input ShipmentInput) (*ShipmentResult, error) {
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 3, InitialInterval: time.Second},
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	if err := workflow.ExecuteActivity(ctx, PreparePackage, input).Get(ctx, nil); err != nil {
		return nil, err
	}
	if err := workflow.ExecuteActivity(ctx, DispatchCourier, input).Get(ctx, nil); err != nil {
		return nil, err
	}
	if err := workflow.ExecuteActivity(ctx, SendTrackingInfo, input).Get(ctx, nil); err != nil {
		return nil, err
	}

	return &ShipmentResult{
		OrderID:    input.OrderID,
		TrackingID: "track-" + input.OrderID,
		Status:     "shipped",
	}, nil
}
