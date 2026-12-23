package cache

import (
	"sync"
	"time"
)

type entry struct {
	value   []byte
	expires time.Time
	stored  time.Time
}
type Cache struct {
	mu         sync.Mutex
	data       map[string]entry
	ttl        time.Duration
	maxEntries int
	maxBytes   int
	bytes      int
	now        func() time.Time
}

// New preserves the existing non-expiring page JSON cache.
func New() *Cache { return &Cache{data: make(map[string]entry), now: time.Now} }

// NewTTL creates a bounded, lazily expiring cache without background workers.
func NewTTL(ttl time.Duration, maxEntries, maxBytes int) *Cache {
	return &Cache{data: make(map[string]entry), ttl: ttl, maxEntries: maxEntries, maxBytes: maxBytes, now: time.Now}
}
func (c *Cache) remove(key string) { c.bytes -= len(c.data[key].value); delete(c.data, key) }
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.data[key]
	if !ok {
		return nil, false
	}
	if !e.expires.IsZero() && !c.now().Before(e.expires) {
		c.remove(key)
		return nil, false
	}
	return e.value, true
}
func (c *Cache) Set(key string, value []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.maxBytes > 0 && len(value) > c.maxBytes {
		return
	}
	now := c.now()
	if c.ttl > 0 {
		for k, e := range c.data {
			if !now.Before(e.expires) {
				c.remove(k)
			}
		}
	}
	if _, ok := c.data[key]; ok {
		c.remove(key)
	}
	for (c.maxEntries > 0 && len(c.data) >= c.maxEntries) || (c.maxBytes > 0 && c.bytes+len(value) > c.maxBytes) {
		var oldest string
		var at time.Time
		first := true
		for k, e := range c.data {
			if first || e.stored.Before(at) {
				oldest = k
				at = e.stored
				first = false
			}
		}
		if first {
			break
		}
		c.remove(oldest)
	}
	e := entry{value: value, stored: now}
	if c.ttl > 0 {
		e.expires = now.Add(c.ttl)
	}
	c.data[key] = e
	c.bytes += len(value)
}
