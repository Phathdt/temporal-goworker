package order

import (
	"context"
	"time"

	"github.com/phathdt/temporal-goworker/pkg/logger"
)

type ShipmentInput struct {
	OrderID string `json:"order_id" validate:"required"`
	UserID  string `json:"user_id"  validate:"required"`
	Address string `json:"address"  validate:"required"`
}

type ShipmentResult struct {
	OrderID    string `json:"order_id"`
	TrackingID string `json:"tracking_id"`
	Status     string `json:"status"`
}

func PreparePackage(ctx context.Context, input ShipmentInput) error {
	logger.Info("PreparePackage starting", "order_id", input.OrderID)
	time.Sleep(700 * time.Millisecond)
	logger.Info("PreparePackage done", "order_id", input.OrderID)
	return nil
}

func DispatchCourier(ctx context.Context, input ShipmentInput) error {
	logger.Info("DispatchCourier starting", "order_id", input.OrderID, "address", input.Address)
	time.Sleep(900 * time.Millisecond)
	logger.Info("DispatchCourier done", "order_id", input.OrderID)
	return nil
}

func SendTrackingInfo(ctx context.Context, input ShipmentInput) error {
	logger.Info("SendTrackingInfo starting", "order_id", input.OrderID, "user_id", input.UserID)
	time.Sleep(300 * time.Millisecond)
	logger.Info("SendTrackingInfo done", "order_id", input.OrderID)
	return nil
}
