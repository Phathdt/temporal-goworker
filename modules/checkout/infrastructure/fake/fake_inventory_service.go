package fake

import (
	"context"
	"sync"

	checkoutdomain "temporal-goworker/modules/checkout/domain"
	"temporal-goworker/modules/checkout/domain/interfaces"
	"temporal-goworker/pkg/logger"
)

type fakeInventoryService struct {
	mu       sync.Mutex
	reserved map[string]bool // orderID → reserved
	log      logger.Logger
}

// NewFakeInventoryService returns an in-memory InventoryService for local development.
func NewFakeInventoryService(log logger.Logger) interfaces.InventoryService {
	return &fakeInventoryService{reserved: make(map[string]bool), log: log}
}

func (s *fakeInventoryService) Reserve(ctx context.Context, orderID, productID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Idempotent: no-op if already reserved
	s.reserved[orderID] = true
	s.log.Info("FAKE inventory reserved", "order_id", orderID, "product_id", productID)
	return nil
}

func (s *fakeInventoryService) Release(ctx context.Context, orderID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.reserved, orderID)
	s.log.Info("FAKE inventory released", "order_id", orderID)
	return nil
}

func (s *fakeInventoryService) Confirm(ctx context.Context, orderID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.reserved[orderID] {
		return checkoutdomain.ErrInventoryGone
	}
	s.log.Info("FAKE inventory confirmed", "order_id", orderID)
	return nil
}
