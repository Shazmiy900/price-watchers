package internal

import (
	"context"
	"sync"
	"time"
)

type Cache struct {
	mu       sync.RWMutex
	data     map[string]cacheEntry
	ttl      time.Duration
	loader   func(ctx context.Context, key string) (interface{}, error)
}

type cacheEntry struct {
	value      interface{}
	expiresAt  time.Time
}

func NewCache(ttl time.Duration, loader func(ctx context.Context, key string) (interface{}, error)) *Cache {
	c := &Cache{
		data:   make(map[string]cacheEntry),
		ttl:    ttl,
		loader: loader,
	}
	return c
}

func (c *Cache) Get(ctx context.Context, key string) (interface{}, error) {
	c.mu.RLock()
	entry, ok := c.data[key]
	c.mu.RUnlock()

	if ok && time.Now().Before(entry.expiresAt) {
		return entry.value, nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok = c.data[key]
	if ok && time.Now().Before(entry.expiresAt) {
		return entry.value, nil
	}

	val, err := c.loader(ctx, key)
	if err != nil {
		return nil, err
	}

	c.data[key] = cacheEntry{
		value:     val,
		expiresAt: time.Now().Add(c.ttl),
	}
	return val, nil
}

func (c *Cache) Invalidate(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, key)
}
