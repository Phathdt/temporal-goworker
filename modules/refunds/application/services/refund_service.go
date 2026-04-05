package services

import (
	"context"
	"fmt"

	"go.temporal.io/sdk/client"

	ordertemporal "temporal-goworker/modules/orders/infrastructure/temporal"
	"temporal-goworker/modules/refunds/domain/entities"
	"temporal-goworker/modules/refunds/domain/interfaces"
	refundtemporal "temporal-goworker/modules/refunds/infrastructure/temporal"
	pkgotel "temporal-goworker/pkg/otel"
	pkgtemporal "temporal-goworker/pkg/temporal"
)

type refundService struct {
	repo     interfaces.RefundRepository
	temporal pkgtemporal.Client
}

func NewRefundService(repo interfaces.RefundRepository, tc pkgtemporal.Client) interfaces.RefundService {
	return &refundService{repo: repo, temporal: tc}
}

func (s *refundService) CreateRefund(ctx context.Context, orderID, userID, reason string, amount float64) (client.WorkflowRun, error) {
	ctx, span := pkgotel.StartSpan(ctx, "RefundService.CreateRefund")
	defer span.End()

	if err := s.repo.Save(ctx, &entities.Refund{
		OrderID: orderID,
		UserID:  userID,
		Amount:  amount,
		Reason:  reason,
		Status:  "pending",
	}); err != nil {
		return nil, err
	}

	we, err := s.temporal.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        fmt.Sprintf("refund-%s", orderID),
		TaskQueue: ordertemporal.TaskQueue,
	}, refundtemporal.RefundWorkflow, refundtemporal.RefundInput{
		OrderID: orderID,
		UserID:  userID,
		Amount:  amount,
		Reason:  reason,
	})
	if err != nil {
		return nil, err
	}

	_ = s.repo.Save(ctx, &entities.Refund{
		OrderID:    orderID,
		UserID:     userID,
		Amount:     amount,
		Reason:     reason,
		Status:     "processing",
		WorkflowID: we.GetID(),
		RunID:      we.GetRunID(),
	})

	return we, nil
}
