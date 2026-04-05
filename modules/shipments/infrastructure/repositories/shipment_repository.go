package repositories

import (
	"context"
	"sync"
	"time"

	"temporal-goworker/modules/shipments/domain/entities"
	"temporal-goworker/modules/shipments/domain/interfaces"
	pkgotel "temporal-goworker/pkg/otel"
)

type shipmentRepository struct {
	mu      sync.RWMutex
	records map[string]*entities.Shipment
}

func NewShipmentRepository() interfaces.ShipmentRepository {
	return &shipmentRepository{records: make(map[string]*entities.Shipment)}
}

func (r *shipmentRepository) Save(ctx context.Context, shipment *entities.Shipment) error {
	_, span := pkgotel.StartSpan(ctx, "ShipmentRepository.Save")
	defer span.End()

	time.Sleep(20 * time.Millisecond)

	r.mu.Lock()
	defer r.mu.Unlock()
	r.records[shipment.OrderID] = shipment
	return nil
}

func (r *shipmentRepository) FindByOrderID(ctx context.Context, orderID string) (*entities.Shipment, bool) {
	_, span := pkgotel.StartSpan(ctx, "ShipmentRepository.FindByOrderID")
	defer span.End()

	time.Sleep(15 * time.Millisecond)

	r.mu.RLock()
	defer r.mu.RUnlock()
	rec, ok := r.records[orderID]
	return rec, ok
}
