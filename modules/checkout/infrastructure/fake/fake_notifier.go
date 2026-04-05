package fake

import (
	"context"

	"temporal-goworker/modules/checkout/domain/interfaces"
	"temporal-goworker/pkg/logger"
)

type fakeNotifier struct {
	log logger.Logger
}

// NewFakeNotifier returns a notifier that logs emails instead of sending them.
func NewFakeNotifier(log logger.Logger) interfaces.Notifier {
	return &fakeNotifier{log: log}
}

func (n *fakeNotifier) SendConfirmEmail(ctx context.Context, orderID, userID string) error {
	n.log.Info("FAKE email: order_confirmed", "order_id", orderID, "user_id", userID)
	return nil
}

func (n *fakeNotifier) SendTimeoutEmail(ctx context.Context, orderID, userID string) error {
	n.log.Info("FAKE email: payment_timeout", "order_id", orderID, "user_id", userID)
	return nil
}

func (n *fakeNotifier) SendReviewRequest(ctx context.Context, orderID, userID string) error {
	n.log.Info("FAKE email: review_request", "order_id", orderID, "user_id", userID)
	return nil
}
