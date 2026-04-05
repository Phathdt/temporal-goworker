package repositories

import (
	"context"
	"sync"
	"time"

	"temporal-goworker/modules/orders/domain/entities"
	"temporal-goworker/modules/orders/domain/interfaces"
	pkgotel "temporal-goworker/pkg/otel"
)

type orderRepository struct {
	mu      sync.RWMutex
	records map[string]*entities.Order
}

func NewOrderRepository() interfaces.OrderRepository {
	return &orderRepository{records: make(map[string]*entities.Order)}
}

func (r *orderRepository) Save(ctx context.Context, order *entities.Order) error {
	_, span := pkgotel.StartSpan(ctx, "OrderRepository.Save")
	defer span.End()

	time.Sleep(20 * time.Millisecond) // simulate DB write

	r.mu.Lock()
	defer r.mu.Unlock()
	r.records[order.OrderID] = order
	return nil
}

func (r *orderRepository) FindByID(ctx context.Context, orderID string) (*entities.Order, bool) {
	_, span := pkgotel.StartSpan(ctx, "OrderRepository.FindByID")
	defer span.End()

	time.Sleep(15 * time.Millisecond) // simulate DB read

	r.mu.RLock()
	defer r.mu.RUnlock()
	rec, ok := r.records[orderID]
	return rec, ok
}
