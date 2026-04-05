package interfaces

import (
	"context"

	"go.temporal.io/sdk/client"
)

type OrderService interface {
	CreateOrder(ctx context.Context, orderID, userID, productID string, amount float64) (client.WorkflowRun, error)
	GetOrder(ctx context.Context, orderID string) (map[string]any, error)
}
