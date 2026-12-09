package lfu

import (
	"sync"
	"testing"
)

func TestLFUEvictionAndTieBreak(t *testing.T) {
	c, _ := New[int, string](2)
	c.Put(1, "one")
	c.Put(2, "two")
	c.Get(1)
	c.Put(3, "three")
	if _, ok := c.Get(2); ok {
		t.Fatal("least frequent item should be evicted")
	}
	if _, ok := c.Get(1); !ok {
		t.Fatal("frequent item missing")
	}
}
func TestResize(t *testing.T) {
	c, _ := New[int, int](3)
	c.Put(1, 1)
	c.Put(2, 2)
	c.Put(3, 3)
	c.Get(1)
	c.Resize(1)
	if c.Len() != 1 {
		t.Fatal("resize failed")
	}
}

func TestLFUFrequencyGapEviction(t *testing.T) {
	c, _ := New[string, int](3)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3)
	for i := 0; i < 8; i++ {
		c.Get("a")
	}
	for i := 0; i < 3; i++ {
		c.Get("b")
	}
	// Remove the frequency-2 entry to create a gap, then touch the minimum.
	c.Remove("b")
	c.Get("c")
	c.Put("d", 4)
	if c.Len() != 3 {
		t.Fatalf("expected 3 entries, got %d", c.Len())
	}
	if got, ok := c.Get("d"); !ok || got != 4 {
		t.Fatalf("expected d=4, got %d, ok=%v", got, ok)
	}
}
func BenchmarkLFUGetHit(b *testing.B) {
	c, _ := New[int, int](1024)
	for i := 0; i < 1024; i++ {
		c.Put(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Get(i % 1024)
	}
}

func TestLFUTieBreaksByLeastRecent(t *testing.T) {
	c, _ := New[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Get("a")
	c.Get("b")
	c.Get("a")
	// a has frequency 3, b frequency 2; adding c must evict b.
	evicted, _, ok := c.Put("c", 3)
	if !ok || evicted != "b" {
		t.Fatalf("expected b eviction, got %q", evicted)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}
func TestLFUPeekDoesNotIncreaseFrequency(t *testing.T) {
	c, _ := New[string, int](2)
	c.Put("x", 7)
	before := c.Snapshot()[0].Frequency
	if v, ok := c.Peek("x"); !ok || v != 7 {
		t.Fatal("peek failed")
	}
	after := c.Snapshot()[0].Frequency
	if before != after {
		t.Fatal("peek changed frequency")
	}
}
func TestLFUResizeAndClear(t *testing.T) {
	c, _ := New[int, int](3)
	c.Put(1, 1)
	c.Put(2, 2)
	c.Put(3, 3)
	if err := c.Resize(1); err != nil {
		t.Fatal(err)
	}
	if c.Len() != 1 {
		t.Fatalf("expected one item, got %d", c.Len())
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	c.Clear()
	if c.Len() != 0 || c.Capacity() != 1 {
		t.Fatal("clear should empty items but preserve capacity")
	}
}

func TestLFUConcurrentAccess(t *testing.T) {
	c, _ := New[int, int](64)
	var wg sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				key := (i + id) % 100
				c.Put(key, i)
				c.Get(key)
				c.Peek(key)
				c.Contains(key)
			}
		}(worker)
	}
	wg.Wait()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}
