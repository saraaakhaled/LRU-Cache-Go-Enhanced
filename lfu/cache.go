// Package lfu implements Least Frequently Used eviction with LRU tie-breaking.
package lfu

import (
	"container/list"
	"errors"
	"sync"
)

var ErrInvalidCapacity = errors.New("capacity must be greater than zero")

type Item[K comparable, V any] struct {
	Key       K      `json:"key"`
	Value     V      `json:"value"`
	Frequency uint64 `json:"frequency"`
}
type node[K comparable, V any] struct {
	key   K
	value V
	freq  uint64
	el    *list.Element
}
type bucket[K comparable, V any] struct {
	freq      uint64
	items     *list.List
	orderNode *list.Element
}
type Cache[K comparable, V any] struct {
	mu                      sync.Mutex
	capacity                int
	items                   map[K]*node[K, V]
	buckets                 map[uint64]*bucket[K, V]
	freqOrder               *list.List
	min                     uint64
	hits, misses, evictions uint64
}

func New[K comparable, V any](cap int) (*Cache[K, V], error) {
	if cap <= 0 {
		return nil, ErrInvalidCapacity
	}
	return &Cache[K, V]{capacity: cap, items: map[K]*node[K, V]{}, buckets: map[uint64]*bucket[K, V]{}, freqOrder: list.New()}, nil
}
func (c *Cache[K, V]) Len() int      { c.mu.Lock(); defer c.mu.Unlock(); return len(c.items) }
func (c *Cache[K, V]) Capacity() int { c.mu.Lock(); defer c.mu.Unlock(); return c.capacity }
func (c *Cache[K, V]) touch(n *node[K, V]) {
	oldBucket := c.buckets[n.freq]
	nextFreq := n.freq + 1
	nextBucket := c.buckets[nextFreq]
	if nextBucket == nil {
		nextBucket = &bucket[K, V]{freq: nextFreq, items: list.New()}
		// Frequencies are consecutive for this node's transition, so insert the
		// new bucket immediately after its old bucket in the sorted frequency list.
		nextBucket.orderNode = c.freqOrder.InsertAfter(nextBucket, oldBucket.orderNode)
		c.buckets[nextFreq] = nextBucket
	}
	oldBucket.items.Remove(n.el)
	if oldBucket.items.Len() == 0 {
		delete(c.buckets, n.freq)
		c.freqOrder.Remove(oldBucket.orderNode)
	}
	n.freq = nextFreq
	n.el = nextBucket.items.PushBack(n)
	c.updateMin()
}
func (c *Cache[K, V]) updateMin() {
	if front := c.freqOrder.Front(); front != nil {
		c.min = front.Value.(*bucket[K, V]).freq
	} else {
		c.min = 0
	}
}

func (c *Cache[K, V]) Get(k K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, ok := c.items[k]
	if !ok {
		c.misses++
		var z V
		return z, false
	}
	c.hits++
	c.touch(n)
	return n.value, true
}
func (c *Cache[K, V]) Put(k K, v V) (K, V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if n, ok := c.items[k]; ok {
		n.value = v
		c.touch(n)
		var a K
		var b V
		return a, b, false
	}
	var ek K
	var ev V
	did := false
	if len(c.items) == c.capacity {
		b := c.freqOrder.Front().Value.(*bucket[K, V])
		el := b.items.Front()
		n := el.Value.(*node[K, V])
		ek, ev, did = n.key, n.value, true
		b.items.Remove(el)
		delete(c.items, n.key)
		if b.items.Len() == 0 {
			delete(c.buckets, b.freq)
			c.freqOrder.Remove(b.orderNode)
		}
		c.evictions++
	}
	n := &node[K, V]{key: k, value: v, freq: 1}
	b := c.buckets[1]
	if b == nil {
		b = &bucket[K, V]{freq: 1, items: list.New()}
		b.orderNode = c.freqOrder.PushFront(b)
		c.buckets[1] = b
	}
	n.el = b.items.PushBack(n)
	c.items[k] = n
	c.updateMin()
	return ek, ev, did
}
func (c *Cache[K, V]) Remove(k K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, ok := c.items[k]
	if !ok {
		var z V
		return z, false
	}
	b := c.buckets[n.freq]
	b.items.Remove(n.el)
	if b.items.Len() == 0 {
		delete(c.buckets, n.freq)
		c.freqOrder.Remove(b.orderNode)
		c.updateMin()
	}
	delete(c.items, k)
	return n.value, true
}
func (c *Cache[K, V]) Resize(cap int) error {
	if cap <= 0 {
		return ErrInvalidCapacity
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.capacity = cap
	for len(c.items) > cap {
		b := c.freqOrder.Front().Value.(*bucket[K, V])
		n := b.items.Front().Value.(*node[K, V])
		b.items.Remove(n.el)
		delete(c.items, n.key)
		if b.items.Len() == 0 {
			delete(c.buckets, b.freq)
			c.freqOrder.Remove(b.orderNode)
			c.updateMin()
		}
		c.evictions++
	}
	return nil
}
func (c *Cache[K, V]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = map[K]*node[K, V]{}
	c.buckets = map[uint64]*bucket[K, V]{}
	c.freqOrder.Init()
	c.min = 0
}
func (c *Cache[K, V]) Snapshot() []Item[K, V] {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]Item[K, V], 0, len(c.items))
	for bucketNode := c.freqOrder.Front(); bucketNode != nil; bucketNode = bucketNode.Next() {
		b := bucketNode.Value.(*bucket[K, V])
		for e := b.items.Front(); e != nil; e = e.Next() {
			n := e.Value.(*node[K, V])
			out = append(out, Item[K, V]{n.key, n.value, n.freq})
		}
	}
	return out
}

type Stats struct {
	Hits      uint64 `json:"hits"`
	Misses    uint64 `json:"misses"`
	Evictions uint64 `json:"evictions"`
}

func (c *Cache[K, V]) Stats() Stats {
	c.mu.Lock()
	defer c.mu.Unlock()
	return Stats{c.hits, c.misses, c.evictions}
}

// Peek reads a value without increasing its frequency.
func (c *Cache[K, V]) Peek(k K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n, ok := c.items[k]
	if !ok {
		var zero V
		return zero, false
	}
	return n.value, true
}

func (c *Cache[K, V]) Contains(k K) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.items[k]
	return ok
}

func (c *Cache[K, V]) HitRate() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	total := c.hits + c.misses
	if total == 0 {
		return 0
	}
	return float64(c.hits) / float64(total) * 100
}

// Validate checks bucket membership, frequency consistency, and capacity invariants.
func (c *Cache[K, V]) Validate() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	count := 0
	min := uint64(0)
	previous := uint64(0)
	seen := make(map[K]bool, len(c.items))
	bucketCount := 0
	for e := c.freqOrder.Front(); e != nil; e = e.Next() {
		b, ok := e.Value.(*bucket[K, V])
		if !ok || b == nil {
			return errors.New("invalid frequency list entry")
		}
		if b.orderNode != e || b.items == nil || b.items.Len() == 0 {
			return errors.New("invalid or empty frequency bucket")
		}
		if previous != 0 && b.freq <= previous {
			return errors.New("frequency buckets are not strictly ordered")
		}
		previous = b.freq
		if c.buckets[b.freq] != b {
			return errors.New("frequency map points to wrong bucket")
		}
		if min == 0 {
			min = b.freq
		}
		bucketCount++
		for item := b.items.Front(); item != nil; item = item.Next() {
			n, ok := item.Value.(*node[K, V])
			if !ok || n == nil {
				return errors.New("invalid cache node")
			}
			if n.freq != b.freq {
				return errors.New("node frequency does not match bucket")
			}
			if seen[n.key] {
				return errors.New("duplicate key across buckets")
			}
			seen[n.key] = true
			if c.items[n.key] != n {
				return errors.New("key map points to wrong node")
			}
			count++
		}
	}
	if bucketCount != len(c.buckets) || count != len(c.items) {
		return errors.New("map/list size mismatch")
	}
	if len(c.items) > c.capacity {
		return errors.New("cache exceeds capacity")
	}
	if min != c.min {
		return errors.New("minimum frequency tracker is inconsistent")
	}
	return nil
}
