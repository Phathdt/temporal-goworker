package fake

import (
	"context"

	"temporal-goworker/modules/checkout/domain/interfaces"
	"temporal-goworker/pkg/logger"
)

type fakeWarehouseService struct {
	log logger.Logger
}

// NewFakeWarehouseService returns a warehouse service that logs notifications.
func NewFakeWarehouseService(log logger.Logger) interfaces.WarehouseService {
	return &fakeWarehouseService{log: log}
}

func (w *fakeWarehouseService) Notify(ctx context.Context, orderID, productID string) error {
	w.log.Info("FAKE warehouse: notified", "order_id", orderID, "product_id", productID)
	return nil
}
