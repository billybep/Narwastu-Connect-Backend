package cache

import (
	"sync"
	"testing"
	"time"
)

func TestTTLCacheLifecycle(t *testing.T) {
	c := NewTTLCache[string](50 * time.Millisecond)

	if _, ok := c.Get(); ok {
		t.Fatal("expected cache miss on empty cache")
	}

	c.Set("verse-1")
	got, ok := c.Get()
	if !ok || got != "verse-1" {
		t.Fatalf("Get() = (%q, %v), want (verse-1, true)", got, ok)
	}

	c.Invalidate()
	if _, ok := c.Get(); ok {
		t.Fatal("expected cache miss after Invalidate")
	}

	c.Set("verse-2")
	time.Sleep(70 * time.Millisecond)
	if _, ok := c.Get(); ok {
		t.Fatal("expected cache miss after TTL expiry")
	}
}

func TestTTLCacheConcurrentAccess(t *testing.T) {
	c := NewTTLCache[int](100 * time.Millisecond)
	var wg sync.WaitGroup

	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func(v int) {
			defer wg.Done()
			c.Set(v)
			_, _ = c.Get()
			if v%5 == 0 {
				c.Invalidate()
			}
		}(i)
	}
	wg.Wait()
}
