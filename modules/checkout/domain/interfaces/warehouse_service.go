package interfaces

import "context"

// WarehouseService notifies the warehouse to prepare shipment.
type WarehouseService interface {
	Notify(ctx context.Context, orderID, productID string) error
}
