package interfaces

import (
	"context"

	"temporal-goworker/modules/orders/domain/entities"
)

type OrderRepository interface {
	Save(ctx context.Context, order *entities.Order) error
	FindByID(ctx context.Context, orderID string) (*entities.Order, bool)
}
