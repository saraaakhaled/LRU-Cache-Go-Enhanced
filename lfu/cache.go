// Package lfu implements a Least Frequently Used cache with LRU tie-breaking.
package lfu

import (
	"errors"
	"sort"
)

var ErrInvalidCapacity = errors.New("cache capacity must be greater than zero")

type Entry[K comparable, V any] struct {
	Key   K
	Value V
}
type Stats struct {
	Hits, Misses, Evictions uint64
	HitRate                 float64
}

type node[K comparable, V any] struct {
	key        K
	value      V
	freq       uint64
	prev, next *node[K, V]
	bucket     *bucket[K, V]
}
type bucket[K comparable, V any] struct {
	freq        uint64
	front, back *node[K, V] // oldest -> newest within this frequency
	len         int
}

func (b *bucket[K, V]) pushBack(n *node[K, V]) {
	n.prev = b.back
	n.next = nil
	n.bucket = b
	if b.back == nil {
		b.front = n
	} else {
		b.back.next = n
	}
	b.back = n
	b.len++
}
func (b *bucket[K, V]) remove(n *node[K, V]) {
	if n.prev == nil {
		b.front = n.next
	} else {
		n.prev.next = n.next
	}
	if n.next == nil {
		b.back = n.prev
	} else {
		n.next.prev = n.prev
	}
	n.prev = nil
	n.next = nil
	n.bucket = nil
	b.len--
}

type Cache[K comparable, V any] struct {
	capacity                int
	items                   map[K]*node[K, V]
	buckets                 map[uint64]*bucket[K, V]
	minFreq                 uint64
	hits, misses, evictions uint64
}

func New[K comparable, V any](capacity int) (*Cache[K, V], error) {
	if capacity <= 0 {
		return nil, ErrInvalidCapacity
	}
	return &Cache[K, V]{capacity: capacity, items: make(map[K]*node[K, V], capacity), buckets: make(map[uint64]*bucket[K, V])}, nil
}
func (c *Cache[K, V]) Capacity() int { return c.capacity }
func (c *Cache[K, V]) Len() int      { return len(c.items) }
func (c *Cache[K, V]) touch(n *node[K, V]) {
	old := n.bucket
	old.remove(n)
	if old.len == 0 {
		delete(c.buckets, old.freq)
		if c.minFreq == old.freq {
			c.recomputeMin()
		}
	}
	n.freq++
	next := c.buckets[n.freq]
	if next == nil {
		next = &bucket[K, V]{freq: n.freq}
		c.buckets[n.freq] = next
	}
	next.pushBack(n)
	if c.minFreq == 0 || n.freq < c.minFreq {
		c.minFreq = n.freq
	}
}
func (c *Cache[K, V]) Put(key K, value V) {
	if n, ok := c.items[key]; ok {
		n.value = value
		c.touch(n)
		return
	}
	if len(c.items) == c.capacity {
		c.evict()
	}
	n := &node[K, V]{key: key, value: value, freq: 1}
	b := c.buckets[1]
	if b == nil {
		b = &bucket[K, V]{freq: 1}
		c.buckets[1] = b
	}
	b.pushBack(n)
	c.items[key] = n
	c.minFreq = 1
}
func (c *Cache[K, V]) Get(key K) (V, bool) {
	n, ok := c.items[key]
	if !ok {
		c.misses++
		var zero V
		return zero, false
	}
	c.hits++
	c.touch(n)
	return n.value, true
}
func (c *Cache[K, V]) Peek(key K) (V, bool) {
	n, ok := c.items[key]
	if !ok {
		var zero V
		return zero, false
	}
	return n.value, true
}
func (c *Cache[K, V]) Contains(key K) bool { _, ok := c.items[key]; return ok }
func (c *Cache[K, V]) evict() (Entry[K, V], bool) {
	b := c.buckets[c.minFreq]
	if b == nil || b.front == nil {
		var zero Entry[K, V]
		return zero, false
	}
	n := b.front
	result := Entry[K, V]{Key: n.key, Value: n.value}
	b.remove(n)
	delete(c.items, n.key)
	c.evictions++
	if b.len == 0 {
		delete(c.buckets, b.freq)
		if c.minFreq == b.freq {
			c.recomputeMin()
		}
	}
	return result, true
}
func (c *Cache[K, V]) RemoveOldest() (Entry[K, V], bool) { return c.evict() }
func (c *Cache[K, V]) Remove(key K) bool {
	n, ok := c.items[key]
	if !ok {
		return false
	}
	b := n.bucket
	b.remove(n)
	delete(c.items, key)
	if b.len == 0 {
		delete(c.buckets, b.freq)
		if c.minFreq == b.freq {
			c.recomputeMin()
		}
	}
	return true
}
func (c *Cache[K, V]) recomputeMin() {
	c.minFreq = 0
	for f := range c.buckets {
		if c.minFreq == 0 || f < c.minFreq {
			c.minFreq = f
		}
	}
}
func (c *Cache[K, V]) Resize(capacity int) error {
	if capacity <= 0 {
		return ErrInvalidCapacity
	}
	c.capacity = capacity
	for len(c.items) > capacity {
		c.evict()
	}
	return nil
}
func (c *Cache[K, V]) Clear() {
	c.items = make(map[K]*node[K, V], c.capacity)
	c.buckets = make(map[uint64]*bucket[K, V])
	c.minFreq = 0
	c.hits = 0
	c.misses = 0
	c.evictions = 0
}
func (c *Cache[K, V]) Items() []Entry[K, V] {
	out := make([]Entry[K, V], 0, len(c.items))
	// Sort by frequency ascending, then recency oldest-to-newest.
	freqs := make([]uint64, 0, len(c.buckets))
	for f := range c.buckets {
		freqs = append(freqs, f)
	}
	sort.Slice(freqs, func(i, j int) bool { return freqs[i] < freqs[j] })
	for _, f := range freqs {
		for n := c.buckets[f].front; n != nil; n = n.next {
			out = append(out, Entry[K, V]{Key: n.key, Value: n.value})
		}
	}
	return out
}
func (c *Cache[K, V]) Statistics() Stats {
	total := c.hits + c.misses
	var rate float64
	if total > 0 {
		rate = float64(c.hits) / float64(total) * 100
	}
	return Stats{Hits: c.hits, Misses: c.misses, Evictions: c.evictions, HitRate: rate}
}
func (c *Cache[K, V]) Validate() error {
	if c.capacity <= 0 {
		return errors.New("invalid capacity")
	}
	count := 0
	min := uint64(0)
	for f, b := range c.buckets {
		if b.len == 0 {
			return errors.New("empty frequency bucket retained")
		}
		if min == 0 || f < min {
			min = f
		}
		var prev *node[K, V]
		local := 0
		for n := b.front; n != nil; n = n.next {
			if n.prev != prev || n.bucket != b || n.freq != f {
				return errors.New("broken frequency-list links")
			}
			mapped, ok := c.items[n.key]
			if !ok || mapped != n {
				return errors.New("bucket node missing from map")
			}
			prev = n
			local++
			count++
			if local > len(c.items) {
				return errors.New("cycle detected")
			}
		}
		if prev != b.back || local != b.len {
			return errors.New("bucket length mismatch")
		}
	}
	if count != len(c.items) {
		return errors.New("map/bucket count mismatch")
	}
	if count > c.capacity {
		return errors.New("cache exceeds capacity")
	}
	if count > 0 && min != c.minFreq {
		return errors.New("minimum frequency is incorrect")
	}
	if count == 0 && c.minFreq != 0 {
		return errors.New("empty cache must have min frequency zero")
	}
	return nil
}
