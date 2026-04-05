package services

import (
	"context"
	"fmt"

	"go.temporal.io/sdk/client"

	ordertemporal "temporal-goworker/modules/orders/infrastructure/temporal"
	"temporal-goworker/modules/shipments/domain/entities"
	"temporal-goworker/modules/shipments/domain/interfaces"
	shipmenttemporal "temporal-goworker/modules/shipments/infrastructure/temporal"
	pkgotel "temporal-goworker/pkg/otel"
)

type shipmentService struct {
	repo     interfaces.ShipmentRepository
	temporal client.Client
}

func NewShipmentService(repo interfaces.ShipmentRepository, temporalClient client.Client) interfaces.ShipmentService {
	return &shipmentService{repo: repo, temporal: temporalClient}
}

func (s *shipmentService) CreateShipment(ctx context.Context, orderID, userID, address string) (client.WorkflowRun, error) {
	ctx, span := pkgotel.StartSpan(ctx, "ShipmentService.CreateShipment")
	defer span.End()

	if err := s.repo.Save(ctx, &entities.Shipment{
		OrderID: orderID,
		UserID:  userID,
		Address: address,
		Status:  "pending",
	}); err != nil {
		return nil, err
	}

	we, err := s.temporal.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        fmt.Sprintf("shipment-%s", orderID),
		TaskQueue: ordertemporal.TaskQueue,
	}, shipmenttemporal.ShipmentWorkflow, shipmenttemporal.ShipmentInput{
		OrderID: orderID,
		UserID:  userID,
		Address: address,
	})
	if err != nil {
		return nil, err
	}

	_ = s.repo.Save(ctx, &entities.Shipment{
		OrderID:    orderID,
		UserID:     userID,
		Address:    address,
		Status:     "processing",
		WorkflowID: we.GetID(),
		RunID:      we.GetRunID(),
	})

	return we, nil
}
