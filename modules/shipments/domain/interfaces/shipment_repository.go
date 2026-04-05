package interfaces

import (
	"context"

	"temporal-goworker/modules/shipments/domain/entities"
)

type ShipmentRepository interface {
	Save(ctx context.Context, shipment *entities.Shipment) error
	FindByOrderID(ctx context.Context, orderID string) (*entities.Shipment, bool)
}
