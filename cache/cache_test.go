package cache

import (
	"testing"
	"time"
)

func TestTTL(t *testing.T) {
	c := NewTTL(30*time.Minute, 2, 10)
	now := time.Now()
	c.now = func() time.Time { return now }
	c.Set("a", []byte("old"))
	now = now.Add(29 * time.Minute)
	if _, ok := c.Get("a"); !ok {
		t.Fatal("early expiry")
	}
	now = now.Add(time.Minute)
	if _, ok := c.Get("a"); ok {
		t.Fatal("expired entry returned")
	}
	c.Set("a", []byte("new"))
	if v, ok := c.Get("a"); !ok || string(v) != "new" {
		t.Fatal("refresh failed")
	}
}
func TestBounds(t *testing.T) {
	c := NewTTL(time.Minute, 2, 5)
	now := time.Now()
	c.now = func() time.Time { return now }
	c.Set("a", []byte("aa"))
	now = now.Add(time.Second)
	c.Set("b", []byte("bb"))
	now = now.Add(time.Second)
	c.Set("c", []byte("cc"))
	if _, ok := c.Get("a"); ok {
		t.Fatal("oldest not evicted")
	}
	c.Set("large", []byte("123456"))
	if _, ok := c.Get("large"); ok {
		t.Fatal("oversized entry cached")
	}
}
