package order

import (
	"context"

	"github.com/phathdt/tempora-goworker/pkg/logger"
)

func ValidatePayment(ctx context.Context, input OrderInput) error {
	logger.Info("validating payment", "order_id", input.OrderID)
	// Call payment service, check balance, etc.
	return nil
}

func ReserveInventory(ctx context.Context, input OrderInput) error {
	logger.Info("reserving inventory", "product_id", input.ProductID, "order_id", input.OrderID)
	// Call inventory service
	return nil
}

func ChargePayment(ctx context.Context, input OrderInput) error {
	logger.Info("charging payment", "amount", input.Amount, "order_id", input.OrderID)
	// Call Stripe/VNPay/etc.
	return nil
}

func ReleaseInventory(ctx context.Context, input OrderInput) error {
	logger.Info("releasing inventory", "order_id", input.OrderID)
	// Compensation activity: undo ReserveInventory
	return nil
}

func SendConfirmation(ctx context.Context, input OrderInput) error {
	logger.Info("sending confirmation", "order_id", input.OrderID, "user_id", input.UserID)
	// Call email/notification service
	return nil
}
