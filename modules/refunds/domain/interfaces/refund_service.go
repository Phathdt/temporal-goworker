package interfaces

import (
	"context"

	"go.temporal.io/sdk/client"
)

type RefundService interface {
	CreateRefund(ctx context.Context, orderID, userID, reason string, amount float64) (client.WorkflowRun, error)
}
