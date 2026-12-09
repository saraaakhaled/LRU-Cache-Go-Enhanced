// Package lru implements a fixed-capacity Least Recently Used cache.
package lru

import (
	"errors"
	"fmt"
)

var ErrInvalidCapacity = errors.New("cache capacity must be greater than zero")

// Cache is not safe for concurrent use. Use SafeCache when sharing it between goroutines.
type Cache[K comparable, V any] struct {
	capacity  int
	items     map[K]*node[K, V]
	order     list[K, V]
	hits      uint64
	misses    uint64
	evictions uint64
}

type Entry[K comparable, V any] struct {
	Key   K
	Value V
}

type Stats struct {
	Hits      uint64
	Misses    uint64
	Evictions uint64
	HitRate   float64
}

func New[K comparable, V any](capacity int) (*Cache[K, V], error) {
	if capacity <= 0 {
		return nil, ErrInvalidCapacity
	}
	return &Cache[K, V]{capacity: capacity, items: make(map[K]*node[K, V], capacity)}, nil
}

func (c *Cache[K, V]) Capacity() int { return c.capacity }
func (c *Cache[K, V]) Len() int      { return len(c.items) }

// Put inserts or updates an entry. A full cache evicts its LRU entry.
func (c *Cache[K, V]) Put(key K, value V) {
	if existing, ok := c.items[key]; ok {
		existing.value = value
		c.order.moveToBack(existing)
		return
	}
	if len(c.items) == c.capacity {
		c.evictOldest()
	}
	entry := &node[K, V]{key: key, value: value}
	c.order.pushBack(entry)
	c.items[key] = entry
}

func (c *Cache[K, V]) evictOldest() (Entry[K, V], bool) {
	oldest := c.order.front
	if oldest == nil {
		var zero Entry[K, V]
		return zero, false
	}
	result := Entry[K, V]{Key: oldest.key, Value: oldest.value}
	c.order.remove(oldest)
	delete(c.items, oldest.key)
	c.evictions++
	return result, true
}

// Get retrieves a value and makes a hit the most recently used entry.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	entry, ok := c.items[key]
	if !ok {
		c.misses++
		var zero V
		return zero, false
	}
	c.hits++
	c.order.moveToBack(entry)
	return entry.value, true
}

// Peek reads a value without changing recency or hit/miss statistics.
func (c *Cache[K, V]) Peek(key K) (V, bool) {
	entry, ok := c.items[key]
	if !ok {
		var zero V
		return zero, false
	}
	return entry.value, true
}

// Contains checks existence without changing recency or statistics.
func (c *Cache[K, V]) Contains(key K) bool {
	_, ok := c.items[key]
	return ok
}

// Remove deletes a key. It returns false when the key is absent.
func (c *Cache[K, V]) Remove(key K) bool {
	entry, ok := c.items[key]
	if !ok {
		return false
	}
	c.order.remove(entry)
	delete(c.items, key)
	return true
}

// RemoveOldest explicitly removes and returns the current LRU entry.
func (c *Cache[K, V]) RemoveOldest() (Entry[K, V], bool) {
	return c.evictOldest()
}

// Resize changes capacity and evicts LRU entries until the cache fits.
func (c *Cache[K, V]) Resize(capacity int) error {
	if capacity <= 0 {
		return ErrInvalidCapacity
	}
	c.capacity = capacity
	for len(c.items) > c.capacity {
		c.evictOldest()
	}
	return nil
}

// Keys returns keys ordered from LRU to MRU.
func (c *Cache[K, V]) Keys() []K {
	keys := make([]K, 0, len(c.items))
	for current := c.order.front; current != nil; current = current.next {
		keys = append(keys, current.key)
	}
	return keys
}

// Items returns a detached snapshot ordered from LRU to MRU.
func (c *Cache[K, V]) Items() []Entry[K, V] {
	result := make([]Entry[K, V], 0, len(c.items))
	for current := c.order.front; current != nil; current = current.next {
		result = append(result, Entry[K, V]{Key: current.key, Value: current.value})
	}
	return result
}

// Clear removes all entries and resets all usage counters.
func (c *Cache[K, V]) Clear() {
	c.items = make(map[K]*node[K, V], c.capacity)
	c.order = list[K, V]{}
	c.hits, c.misses, c.evictions = 0, 0, 0
}

func (c *Cache[K, V]) Statistics() Stats {
	total := c.hits + c.misses
	var rate float64
	if total > 0 {
		rate = float64(c.hits) / float64(total) * 100
	}
	return Stats{Hits: c.hits, Misses: c.misses, Evictions: c.evictions, HitRate: rate}
}

// Validate checks map/list consistency and all structural invariants in O(n).
func (c *Cache[K, V]) Validate() error {
	if c.capacity <= 0 {
		return fmt.Errorf("invalid capacity: %d", c.capacity)
	}
	if (c.order.front == nil) != (c.order.back == nil) {
		return errors.New("front/back empty-state mismatch")
	}
	if c.order.front != nil && c.order.front.prev != nil {
		return errors.New("front node has a previous pointer")
	}
	if c.order.back != nil && c.order.back.next != nil {
		return errors.New("back node has a next pointer")
	}
	seen := make(map[*node[K, V]]bool, len(c.items))
	count := 0
	var previous *node[K, V]
	for current := c.order.front; current != nil; current = current.next {
		if seen[current] {
			return errors.New("cycle detected")
		}
		if current.prev != previous {
			return errors.New("broken previous pointer")
		}
		mapped, ok := c.items[current.key]
		if !ok || mapped != current {
			return errors.New("list node does not match map entry")
		}
		seen[current] = true
		previous = current
		count++
	}
	if previous != c.order.back {
		return errors.New("last node does not match back")
	}
	if count != len(c.items) || count != c.order.len {
		return errors.New("map/list length mismatch")
	}
	if count > c.capacity {
		return errors.New("cache exceeds capacity")
	}
	return nil
}
