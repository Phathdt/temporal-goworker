package temporal

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	TaskQueue               = "checkout-task-queue"
	PaymentReceivedSignal   = "payment-received"
	DeliverySignal          = "delivery-confirmed"
	PaymentTimeoutDuration  = 30 * time.Minute
	DeliveryTimeoutDuration = 30 * 24 * time.Hour
)

// CheckoutInput is the workflow input sent when starting a checkout.
type CheckoutInput struct {
	OrderID   string
	UserID    string
	ProductID string
	Amount    float64
}

// CheckoutResult is the final workflow outcome.
type CheckoutResult struct {
	OrderID string
	Status  string // "paid" | "delivered" | "timeout" | "failed"
}

// PaymentSignalPayload is sent by the webhook handler via SignalWorkflow.
type PaymentSignalPayload struct {
	OrderID       string
	Amount        float64
	TransactionID string
	Method        string
}

// DeliverySignalPayload is sent when the order is delivered.
type DeliverySignalPayload struct {
	OrderID        string
	TrackingNumber string
}

// CheckoutWorkflow orchestrates inventory reservation, payment, and delivery.
// It uses workflow.Select to race a payment signal against a 30-minute timer,
// then waits for a delivery signal with a 30-day timeout.
//
// Activity references use an empty Activities stub — Temporal resolves them by
// reflected name and dispatches to the registered *Activities instance on the worker.
func CheckoutWorkflow(ctx workflow.Context, input CheckoutInput) (*CheckoutResult, error) {
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			MaximumAttempts: 3,
			InitialInterval: time.Second,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	// actRef is a nil-field stub used only for type-safe activity name resolution.
	// Temporal uses reflection on the method name; the real instance runs on the worker.
	var actRef Activities

	// 1. Reserve inventory immediately
	if err := workflow.ExecuteActivity(ctx, actRef.CheckoutReserveInventory, input).Get(ctx, nil); err != nil {
		return nil, err
	}

	// 2. Race: payment signal vs 30-min timeout timer
	var paymentInfo PaymentSignalPayload
	timerFired := false

	sel := workflow.NewSelector(ctx)
	sel.AddReceive(workflow.GetSignalChannel(ctx, PaymentReceivedSignal),
		func(ch workflow.ReceiveChannel, _ bool) {
			ch.Receive(ctx, &paymentInfo)
		})
	sel.AddFuture(workflow.NewTimer(ctx, PaymentTimeoutDuration),
		func(_ workflow.Future) { timerFired = true })
	sel.Select(ctx)

	// 3. Timeout path: release inventory + notify user
	if timerFired {
		workflow.ExecuteActivity(ctx, actRef.CheckoutReleaseInventory, input.OrderID, input.UserID).Get(ctx, nil) //nolint:errcheck
		workflow.ExecuteActivity(ctx, actRef.CheckoutSendTimeoutEmail, input.OrderID, input.UserID).Get(ctx, nil) //nolint:errcheck
		return &CheckoutResult{OrderID: input.OrderID, Status: "timeout"}, nil
	}

	// 4. Charge payment; compensate on failure
	if err := workflow.ExecuteActivity(ctx, actRef.CheckoutChargePayment, paymentInfo).Get(ctx, nil); err != nil {
		workflow.ExecuteActivity(ctx, actRef.CheckoutReleaseInventory, input.OrderID, input.UserID).Get(ctx, nil) //nolint:errcheck
		return &CheckoutResult{OrderID: input.OrderID, Status: "failed"}, err
	}

	// 5. Happy path: confirm inventory + notify warehouse + send confirmation email
	workflow.ExecuteActivity(ctx, actRef.CheckoutConfirmInventory, input.OrderID).Get(ctx, nil)                 //nolint:errcheck
	workflow.ExecuteActivity(ctx, actRef.CheckoutNotifyWarehouse, input.OrderID, input.ProductID).Get(ctx, nil) //nolint:errcheck
	workflow.ExecuteActivity(ctx, actRef.CheckoutSendConfirmEmail, input.OrderID, input.UserID).Get(ctx, nil)   //nolint:errcheck

	// 6. Wait for delivery signal with 30-day timeout
	var delivery DeliverySignalPayload
	deliveryReceived := false

	dSel := workflow.NewSelector(ctx)
	dSel.AddReceive(workflow.GetSignalChannel(ctx, DeliverySignal),
		func(ch workflow.ReceiveChannel, _ bool) {
			ch.Receive(ctx, &delivery)
			deliveryReceived = true
		})
	dSel.AddFuture(workflow.NewTimer(ctx, DeliveryTimeoutDuration),
		func(_ workflow.Future) {})
	dSel.Select(ctx)

	if !deliveryReceived {
		// Alert ops team — delivery not confirmed within 30 days
		workflow.ExecuteActivity(ctx, actRef.CheckoutAlertOps, input.OrderID, "delivery_timeout").Get(ctx, nil) //nolint:errcheck
		return &CheckoutResult{OrderID: input.OrderID, Status: "paid"}, nil
	}

	// 7. Send review request after successful delivery
	workflow.ExecuteActivity(ctx, actRef.CheckoutSendReviewRequest, input.OrderID, input.UserID).Get(ctx, nil) //nolint:errcheck
	return &CheckoutResult{OrderID: input.OrderID, Status: "delivered"}, nil
}
