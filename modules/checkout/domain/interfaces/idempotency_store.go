package interfaces

import (
	"context"
	"time"
)

// IdempotencyStore provides at-most-once execution for webhook processing.
type IdempotencyStore interface {
	// SetNX sets key if not exists; returns true if set (first time), false if already exists.
	SetNX(ctx context.Context, key string, ttl time.Duration) (bool, error)
}
