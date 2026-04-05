package repositories

import (
	"context"
	"sync"

	"temporal-goworker/modules/checkout/domain/entities"
	"temporal-goworker/modules/checkout/domain/interfaces"
	pkgotel "temporal-goworker/pkg/otel"
)

type checkoutRepository struct {
	mu    sync.RWMutex
	store map[string]*entities.Checkout
}

// NewCheckoutRepository returns an in-memory CheckoutRepository.
func NewCheckoutRepository() interfaces.CheckoutRepository {
	return &checkoutRepository{store: make(map[string]*entities.Checkout)}
}

func (r *checkoutRepository) Save(ctx context.Context, c *entities.Checkout) error {
	_, span := pkgotel.StartSpan(ctx, "CheckoutRepository.Save")
	defer span.End()

	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[c.OrderID] = c
	return nil
}

func (r *checkoutRepository) FindByOrderID(ctx context.Context, orderID string) (*entities.Checkout, bool) {
	_, span := pkgotel.StartSpan(ctx, "CheckoutRepository.FindByOrderID")
	defer span.End()

	r.mu.RLock()
	defer r.mu.RUnlock()
	rec, ok := r.store[orderID]
	return rec, ok
}
