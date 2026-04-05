package repositories

import (
	"context"
	"sync"
	"time"

	"temporal-goworker/modules/refunds/domain/entities"
	"temporal-goworker/modules/refunds/domain/interfaces"
	pkgotel "temporal-goworker/pkg/otel"
)

type refundRepository struct {
	mu      sync.RWMutex
	records map[string]*entities.Refund
}

func NewRefundRepository() interfaces.RefundRepository {
	return &refundRepository{records: make(map[string]*entities.Refund)}
}

func (r *refundRepository) Save(ctx context.Context, refund *entities.Refund) error {
	_, span := pkgotel.StartSpan(ctx, "RefundRepository.Save")
	defer span.End()

	time.Sleep(20 * time.Millisecond)

	r.mu.Lock()
	defer r.mu.Unlock()
	r.records[refund.OrderID] = refund
	return nil
}

func (r *refundRepository) FindByOrderID(ctx context.Context, orderID string) (*entities.Refund, bool) {
	_, span := pkgotel.StartSpan(ctx, "RefundRepository.FindByOrderID")
	defer span.End()

	time.Sleep(15 * time.Millisecond)

	r.mu.RLock()
	defer r.mu.RUnlock()
	rec, ok := r.records[orderID]
	return rec, ok
}
