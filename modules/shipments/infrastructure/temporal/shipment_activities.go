package temporal

import (
	"context"
	"time"

	"temporal-goworker/pkg/logger"
)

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
