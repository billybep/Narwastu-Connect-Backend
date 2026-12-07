package cache

import (
	"sync"
	"time"
)

// TTLCache stores a single value in memory for a bounded TTL duration.
type TTLCache[T any] struct {
	mu        sync.RWMutex
	ttl       time.Duration
	value     T
	expiresAt time.Time
	hasValue  bool
}

// NewTTLCache creates a thread-safe TTLCache with the given expiration duration.
func NewTTLCache[T any](ttl time.Duration) *TTLCache[T] {
	return &TTLCache[T]{ttl: ttl}
}

// Get returns the cached value and true if it is still within its TTL.
func (c *TTLCache[T]) Get() (T, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.hasValue || time.Now().After(c.expiresAt) {
		var zero T
		return zero, false
	}
	return c.value, true
}

// Set stores a value and resets its expiration deadline.
func (c *TTLCache[T]) Set(val T) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.value = val
	c.hasValue = true
	c.expiresAt = time.Now().Add(c.ttl)
}

// Invalidate clears the cached value.
func (c *TTLCache[T]) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()

	var zero T
	c.value = zero
	c.hasValue = false
	c.expiresAt = time.Time{}
}
