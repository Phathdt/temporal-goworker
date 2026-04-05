package interfaces

import "context"

// InventoryService manages product inventory reservations.
type InventoryService interface {
	Reserve(ctx context.Context, orderID, productID string) error
	Release(ctx context.Context, orderID string) error
	Confirm(ctx context.Context, orderID string) error
}
