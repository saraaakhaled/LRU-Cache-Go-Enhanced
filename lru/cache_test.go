package lru

import (
	"sync"
	"testing"
)

func TestEvictionOrder(t *testing.T) {
	c := MustNew[int, string](2)
	c.Put(1, "one")
	c.Put(2, "two")
	c.Get(1)
	c.Put(3, "three")
	if c.Contains(2) || !c.Contains(1) || !c.Contains(3) {
		t.Fatal("wrong LRU eviction")
	}
	if e := c.Validate(); e != nil {
		t.Fatal(e)
	}
}
func TestUpdateDoesNotGrow(t *testing.T) {
	c := MustNew[string, int](1)
	c.Put("a", 1)
	c.Put("a", 2)
	v, ok := c.Get("a")
	if !ok || v != 2 || c.Len() != 1 {
		t.Fatal("update failed")
	}
}
func TestResize(t *testing.T) {
	c := MustNew[int, int](3)
	c.Put(1, 1)
	c.Put(2, 2)
	c.Put(3, 3)
	if e := c.Resize(1); e != nil {
		t.Fatal(e)
	}
	s := c.Snapshot()
	if len(s) != 1 || s[0].Key != 3 {
		t.Fatalf("unexpected snapshot: %+v", s)
	}
}
func TestStats(t *testing.T) {
	c := MustNew[int, int](2)
	c.Put(1, 1)
	c.Get(1)
	c.Get(9)
	if c.Stats().Hits != 1 || c.Stats().Misses != 1 || c.HitRate() != 50 {
		t.Fatal("stats mismatch")
	}
}
func TestConcurrentAccess(t *testing.T) {
	c := MustNew[int, int](32)
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				c.Put(i%40, g)
				c.Get(i % 40)
				c.Peek(i % 40)
			}
		}(g)
	}
	wg.Wait()
	if e := c.Validate(); e != nil {
		t.Fatal(e)
	}
}
func TestInvalidCapacity(t *testing.T) {
	if _, e := New[int, int](0); e == nil {
		t.Fatal("expected error")
	}
}

func BenchmarkLRUGetHit(b *testing.B) {
	c := MustNew[int, int](1024)
	for i := 0; i < 1024; i++ {
		c.Put(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Get(i % 1024)
	}
}
func BenchmarkLRUPutEvict(b *testing.B) {
	c := MustNew[int, int](1024)
	for i := 0; i < 1024; i++ {
		c.Put(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Put(1024+i, i)
	}
}
