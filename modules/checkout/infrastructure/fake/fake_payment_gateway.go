package fake

import (
	"context"

	"temporal-goworker/modules/checkout/domain/entities"
	"temporal-goworker/modules/checkout/domain/interfaces"
	"temporal-goworker/pkg/logger"
)

type fakePaymentGateway struct {
	log logger.Logger
}

// NewFakePaymentGateway returns a payment gateway that always succeeds.
func NewFakePaymentGateway(log logger.Logger) interfaces.PaymentGateway {
	return &fakePaymentGateway{log: log}
}

func (g *fakePaymentGateway) Charge(ctx context.Context, info entities.PaymentInfo) error {
	g.log.Info("FAKE payment charged",
		"order_id", info.OrderID,
		"amount", info.Amount,
		"transaction_id", info.TransactionID,
		"method", info.Method,
	)
	return nil
}

func (g *fakePaymentGateway) Refund(ctx context.Context, transactionID string, amount float64) error {
	g.log.Info("FAKE payment refunded", "transaction_id", transactionID, "amount", amount)
	return nil
}
