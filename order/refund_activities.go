package order

import (
	"context"
	"time"

	"github.com/phathdt/temporal-goworker/pkg/logger"
)

type RefundInput struct {
	OrderID string  `json:"order_id" validate:"required"`
	UserID  string  `json:"user_id"  validate:"required"`
	Amount  float64 `json:"amount"   validate:"required,gt=0"`
	Reason  string  `json:"reason"`
}

type RefundResult struct {
	OrderID  string `json:"order_id"`
	RefundID string `json:"refund_id"`
	Status   string `json:"status"`
}

func ValidateRefund(ctx context.Context, input RefundInput) error {
	logger.Info("ValidateRefund starting", "order_id", input.OrderID, "amount", input.Amount)
	time.Sleep(400 * time.Millisecond)
	logger.Info("ValidateRefund done", "order_id", input.OrderID)
	return nil
}

func ProcessRefund(ctx context.Context, input RefundInput) error {
	logger.Info("ProcessRefund starting", "order_id", input.OrderID, "amount", input.Amount)
	time.Sleep(1000 * time.Millisecond)
	logger.Info("ProcessRefund done", "order_id", input.OrderID)
	return nil
}

func NotifyRefund(ctx context.Context, input RefundInput) error {
	logger.Info("NotifyRefund starting", "order_id", input.OrderID, "user_id", input.UserID)
	time.Sleep(300 * time.Millisecond)
	logger.Info("NotifyRefund done", "order_id", input.OrderID)
	return nil
}
