// Package lru implements a generic, concurrency-safe Least Recently Used cache.
// The implementation uses a hash map plus a custom doubly linked list so Get,
// Put, Remove and eviction are O(1) on average.
package lru

import (
	"errors"
	"fmt"
	"lru-cache-library/internal/dlist"
	"sync"
)

var ErrInvalidCapacity = errors.New("capacity must be greater than zero")

type entry[K comparable, V any] struct {
	key   K
	value V
}
type Stats struct {
	Hits      uint64 `json:"hits"`
	Misses    uint64 `json:"misses"`
	Evictions uint64 `json:"evictions"`
	Sets      uint64 `json:"sets"`
	Deletes   uint64 `json:"deletes"`
}
type Item[K comparable, V any] struct {
	Key   K   `json:"key"`
	Value V   `json:"value"`
	Rank  int `json:"rank"`
}
type Cache[K comparable, V any] struct {
	mu       sync.RWMutex
	capacity int
	items    map[K]*dlist.Node[entry[K, V]]
	order    dlist.List[entry[K, V]]
	stats    Stats
}

func New[K comparable, V any](capacity int) (*Cache[K, V], error) {
	if capacity <= 0 {
		return nil, ErrInvalidCapacity
	}
	return &Cache[K, V]{capacity: capacity, items: make(map[K]*dlist.Node[entry[K, V]])}, nil
}
func MustNew[K comparable, V any](capacity int) *Cache[K, V] {
	c, e := New[K, V](capacity)
	if e != nil {
		panic(e)
	}
	return c
}
func (c *Cache[K, V]) Capacity() int { c.mu.RLock(); defer c.mu.RUnlock(); return c.capacity }
func (c *Cache[K, V]) Len() int      { c.mu.RLock(); defer c.mu.RUnlock(); return len(c.items) }
func (c *Cache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, ok := c.items[key]
	if !ok {
		c.stats.Misses++
		var z V
		return z, false
	}
	c.order.MoveToBack(n)
	c.stats.Hits++
	return n.Value.value, true
}

// Peek returns a value without changing recency or hit/miss counters.
func (c *Cache[K, V]) Peek(key K) (V, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	n, ok := c.items[key]
	if !ok {
		var z V
		return z, false
	}
	return n.Value.value, true
}
func (c *Cache[K, V]) Put(key K, value V) (K, V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stats.Sets++
	if n, ok := c.items[key]; ok {
		n.Value.value = value
		c.order.MoveToBack(n)
		var zk K
		var zv V
		return zk, zv, false
	}
	var ek K
	var ev V
	did := false
	if len(c.items) >= c.capacity {
		old := c.order.Front()
		e := old.Value
		ek, ev, did = e.key, e.value, true
		delete(c.items, e.key)
		c.order.Remove(old)
		c.stats.Evictions++
	}
	n := c.order.PushBack(entry[K, V]{key, value})
	c.items[key] = n
	return ek, ev, did
}
func (c *Cache[K, V]) Remove(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, ok := c.items[key]
	if !ok {
		var z V
		return z, false
	}
	v := n.Value.value
	delete(c.items, key)
	c.order.Remove(n)
	c.stats.Deletes++
	return v, true
}
func (c *Cache[K, V]) RemoveOldest() (K, V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := c.order.Front()
	if n == nil {
		var k K
		var v V
		return k, v, false
	}
	e := n.Value
	delete(c.items, e.key)
	c.order.Remove(n)
	c.stats.Deletes++
	return e.key, e.value, true
}
func (c *Cache[K, V]) Contains(key K) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.items[key]
	return ok
}
func (c *Cache[K, V]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[K]*dlist.Node[entry[K, V]])
	c.order.Clear()
}
func (c *Cache[K, V]) Resize(capacity int) error {
	if capacity <= 0 {
		return ErrInvalidCapacity
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.capacity = capacity
	for len(c.items) > capacity {
		n := c.order.Front()
		e := n.Value
		delete(c.items, e.key)
		c.order.Remove(n)
		c.stats.Evictions++
	}
	return nil
}

// Snapshot returns items ordered from least to most recently used.
func (c *Cache[K, V]) Snapshot() []Item[K, V] {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Item[K, V], 0, len(c.items))
	rank := 0
	for n := c.order.Front(); n != nil; n = n.Next() {
		e := n.Value
		out = append(out, Item[K, V]{e.key, e.value, rank})
		rank++
	}
	return out
}
func (c *Cache[K, V]) Stats() Stats { c.mu.RLock(); defer c.mu.RUnlock(); return c.stats }
func (c *Cache[K, V]) HitRate() float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	total := c.stats.Hits + c.stats.Misses
	if total == 0 {
		return 0
	}
	return float64(c.stats.Hits) / float64(total) * 100
}

// Validate checks map/list consistency and capacity invariants; useful in tests and debugging.
func (c *Cache[K, V]) Validate() error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if len(c.items) != c.order.Len() {
		return fmt.Errorf("map/list size mismatch: %d != %d", len(c.items), c.order.Len())
	}
	seen := make(map[K]bool, len(c.items))
	for n := c.order.Front(); n != nil; n = n.Next() {
		e := n.Value
		if seen[e.key] {
			return errors.New("duplicate key in linked list")
		}
		seen[e.key] = true
		if c.items[e.key] != n {
			return errors.New("map points to wrong linked-list node")
		}
	}
	if len(c.items) > c.capacity {
		return errors.New("cache exceeds capacity")
	}
	return nil
}
