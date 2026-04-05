package interfaces

import (
	"context"

	"go.temporal.io/sdk/client"
)

type ShipmentService interface {
	CreateShipment(ctx context.Context, orderID, userID, address string) (client.WorkflowRun, error)
}
