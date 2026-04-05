package interfaces

import (
	"context"

	"go.temporal.io/sdk/client"

	"temporal-goworker/modules/checkout/application/dto"
	"temporal-goworker/modules/checkout/domain/entities"
)

// CheckoutService orchestrates the checkout lifecycle via Temporal workflows.
type CheckoutService interface {
	StartCheckout(ctx context.Context, orderID, userID, productID string, amount float64) (client.WorkflowRun, error)
	SignalDelivery(ctx context.Context, orderID string, info entities.DeliveryInfo) error
	SignalPayment(ctx context.Context, payload dto.PaymentWebhookRequest) error
	GetCheckout(ctx context.Context, orderID string) (map[string]any, error)
}
