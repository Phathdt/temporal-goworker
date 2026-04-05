package interfaces

import (
	"context"

	"temporal-goworker/modules/checkout/domain/entities"
)

// CheckoutRepository persists and retrieves checkout records.
type CheckoutRepository interface {
	Save(ctx context.Context, c *entities.Checkout) error
	FindByOrderID(ctx context.Context, orderID string) (*entities.Checkout, bool)
}
