package interfaces

import "context"

// Notifier sends email notifications for checkout lifecycle events.
type Notifier interface {
	SendConfirmEmail(ctx context.Context, orderID, userID string) error
	SendTimeoutEmail(ctx context.Context, orderID, userID string) error
	SendReviewRequest(ctx context.Context, orderID, userID string) error
}
