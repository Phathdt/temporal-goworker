package order

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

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
