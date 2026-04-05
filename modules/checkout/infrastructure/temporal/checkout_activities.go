package temporal

import (
	"context"

	"temporal-goworker/modules/checkout/domain/entities"
	"temporal-goworker/modules/checkout/domain/interfaces"
	"temporal-goworker/pkg/logger"
)

// Activities holds all external service dependencies injected at worker startup.
// Each method is an activity function executed by the Temporal worker.
// Methods are prefixed with "Checkout" to avoid name collisions with other modules.
type Activities struct {
	Inventory interfaces.InventoryService
	Payment   interfaces.PaymentGateway
	Warehouse interfaces.WarehouseService
	Notifier  interfaces.Notifier
	Log       logger.Logger
}

func (a *Activities) CheckoutReserveInventory(ctx context.Context, input CheckoutInput) error {
	a.Log.Info("CheckoutReserveInventory starting", "order_id", input.OrderID, "product_id", input.ProductID)
	return a.Inventory.Reserve(ctx, input.OrderID, input.ProductID)
}

func (a *Activities) CheckoutReleaseInventory(ctx context.Context, orderID, userID string) error {
	a.Log.Info("CheckoutReleaseInventory starting", "order_id", orderID)
	return a.Inventory.Release(ctx, orderID)
}

func (a *Activities) CheckoutChargePayment(ctx context.Context, info PaymentSignalPayload) error {
	a.Log.Info("CheckoutChargePayment starting", "order_id", info.OrderID, "amount", info.Amount)
	return a.Payment.Charge(ctx, entities.PaymentInfo{
		OrderID:       info.OrderID,
		Amount:        info.Amount,
		TransactionID: info.TransactionID,
		Method:        info.Method,
	})
}

func (a *Activities) CheckoutConfirmInventory(ctx context.Context, orderID string) error {
	a.Log.Info("CheckoutConfirmInventory starting", "order_id", orderID)
	return a.Inventory.Confirm(ctx, orderID)
}

func (a *Activities) CheckoutNotifyWarehouse(ctx context.Context, orderID, productID string) error {
	a.Log.Info("CheckoutNotifyWarehouse starting", "order_id", orderID)
	return a.Warehouse.Notify(ctx, orderID, productID)
}

func (a *Activities) CheckoutSendConfirmEmail(ctx context.Context, orderID, userID string) error {
	a.Log.Info("CheckoutSendConfirmEmail starting", "order_id", orderID, "user_id", userID)
	return a.Notifier.SendConfirmEmail(ctx, orderID, userID)
}

func (a *Activities) CheckoutSendTimeoutEmail(ctx context.Context, orderID, userID string) error {
	a.Log.Info("CheckoutSendTimeoutEmail starting", "order_id", orderID, "user_id", userID)
	return a.Notifier.SendTimeoutEmail(ctx, orderID, userID)
}

func (a *Activities) CheckoutSendReviewRequest(ctx context.Context, orderID, userID string) error {
	a.Log.Info("CheckoutSendReviewRequest starting", "order_id", orderID, "user_id", userID)
	return a.Notifier.SendReviewRequest(ctx, orderID, userID)
}

func (a *Activities) CheckoutAlertOps(ctx context.Context, orderID, reason string) error {
	a.Log.Warn("CheckoutAlertOps: ops alert triggered", "order_id", orderID, "reason", reason)
	return nil
}
