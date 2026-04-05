package order

import (
	"context"
	"time"

	"github.com/phathdt/temporal-goworker/pkg/logger"
)

func ValidatePayment(ctx context.Context, input OrderInput) error {
	logger.Info("ValidatePayment starting", "order_id", input.OrderID)
	time.Sleep(500 * time.Millisecond)
	logger.Info("ValidatePayment done", "order_id", input.OrderID)
	return nil
}

func ReserveInventory(ctx context.Context, input OrderInput) error {
	logger.Info("ReserveInventory starting", "product_id", input.ProductID, "order_id", input.OrderID)
	time.Sleep(800 * time.Millisecond)
	logger.Info("ReserveInventory done", "product_id", input.ProductID, "order_id", input.OrderID)
	return nil
}

func ChargePayment(ctx context.Context, input OrderInput) error {
	logger.Info("ChargePayment starting", "amount", input.Amount, "order_id", input.OrderID)
	time.Sleep(1200 * time.Millisecond)
	logger.Info("ChargePayment done", "amount", input.Amount, "order_id", input.OrderID)
	return nil
}

func ReleaseInventory(ctx context.Context, input OrderInput) error {
	logger.Info("ReleaseInventory starting", "order_id", input.OrderID)
	time.Sleep(300 * time.Millisecond)
	logger.Info("ReleaseInventory done", "order_id", input.OrderID)
	return nil
}

func SendConfirmation(ctx context.Context, input OrderInput) error {
	logger.Info("SendConfirmation starting", "order_id", input.OrderID, "user_id", input.UserID)
	time.Sleep(400 * time.Millisecond)
	logger.Info("SendConfirmation done", "order_id", input.OrderID, "user_id", input.UserID)
	return nil
}
