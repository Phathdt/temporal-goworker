package fake

import (
	"context"
	"sync"
	"time"

	"temporal-goworker/modules/checkout/domain/interfaces"
)

type entry struct {
	expiresAt time.Time
}

type fakeIdempotencyStore struct {
	mu    sync.Mutex
	store map[string]entry
}

// NewFakeIdempotencyStore returns an in-memory idempotency store that mimics Redis SETNX with TTL.
func NewFakeIdempotencyStore() interfaces.IdempotencyStore {
	return &fakeIdempotencyStore{store: make(map[string]entry)}
}

// SetNX sets key if not exists or expired; returns true on first write, false if already set.
func (s *fakeIdempotencyStore) SetNX(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if e, ok := s.store[key]; ok && time.Now().Before(e.expiresAt) {
		return false, nil // already processed
	}

	s.store[key] = entry{expiresAt: time.Now().Add(ttl)}
	return true, nil
}
