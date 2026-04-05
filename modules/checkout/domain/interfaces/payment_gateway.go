package interfaces

import (
	"context"

	"temporal-goworker/modules/checkout/domain/entities"
)

// PaymentGateway processes payments and refunds.
type PaymentGateway interface {
	Charge(ctx context.Context, info entities.PaymentInfo) error
	Refund(ctx context.Context, transactionID string, amount float64) error
}
