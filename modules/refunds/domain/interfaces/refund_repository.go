package interfaces

import (
	"context"

	"temporal-goworker/modules/refunds/domain/entities"
)

type RefundRepository interface {
	Save(ctx context.Context, refund *entities.Refund) error
	FindByOrderID(ctx context.Context, orderID string) (*entities.Refund, bool)
}
