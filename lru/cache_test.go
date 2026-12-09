package lru

import (
	"errors"
	"reflect"
	"sync"
	"testing"
)

func mustCache(t *testing.T, capacity int) *Cache[int, string] {
	t.Helper()
	c, err := New[int, string](capacity)
	if err != nil {
		t.Fatal(err)
	}
	return c
}
func assertValid(t *testing.T, c *Cache[int, string]) {
	t.Helper()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}
func TestInvalidCapacity(t *testing.T) {
	for _, n := range []int{0, -1, -10} {
		if _, err := New[int, int](n); !errors.Is(err, ErrInvalidCapacity) {
			t.Errorf("New(%d) err=%v", n, err)
		}
	}
}
func TestPutGetAndZeroValue(t *testing.T) {
	c := mustCache(t, 2)
	c.Put(1, "")
	v, ok := c.Get(1)
	if !ok || v != "" {
		t.Fatalf("got %q,%v", v, ok)
	}
	assertValid(t, c)
}
func TestLRUEvictionAfterGet(t *testing.T) {
	c := mustCache(t, 2)
	c.Put(1, "a")
	c.Put(2, "b")
	c.Get(1)
	c.Put(3, "c")
	if !reflect.DeepEqual(c.Keys(), []int{1, 3}) {
		t.Fatalf("keys=%v", c.Keys())
	}
	if c.Statistics().Evictions != 1 {
		t.Fatal("expected one eviction")
	}
	assertValid(t, c)
}
func TestUpdateMovesToMRUWithoutGrowing(t *testing.T) {
	c := mustCache(t, 2)
	c.Put(1, "a")
	c.Put(2, "b")
	c.Put(1, "updated")
	if c.Len() != 2 || !reflect.DeepEqual(c.Keys(), []int{2, 1}) {
		t.Fatalf("state=%v", c.Items())
	}
	v, _ := c.Peek(1)
	if v != "updated" {
		t.Fatal(v)
	}
	assertValid(t, c)
}
func TestPeekDoesNotChangeStatsOrOrder(t *testing.T) {
	c := mustCache(t, 2)
	c.Put(1, "a")
	c.Put(2, "b")
	c.Peek(1)
	c.Peek(99)
	if !reflect.DeepEqual(c.Keys(), []int{1, 2}) || c.Statistics() != (Stats{}) {
		t.Fatal("Peek mutated cache")
	}
}
func TestContainsRemoveAndRemoveOldest(t *testing.T) {
	c := mustCache(t, 3)
	c.Put(1, "a")
	c.Put(2, "b")
	c.Put(3, "c")
	if !c.Contains(2) || c.Contains(9) || !c.Remove(2) || c.Remove(2) {
		t.Fatal("contains/remove behavior")
	}
	e, ok := c.RemoveOldest()
	if !ok || e.Key != 1 {
		t.Fatalf("oldest=%+v,%v", e, ok)
	}
	assertValid(t, c)
}
func TestResizeEvictsOldestUntilCapacity(t *testing.T) {
	c := mustCache(t, 4)
	for i := 1; i <= 4; i++ {
		c.Put(i, "v")
	}
	c.Get(1)
	if err := c.Resize(2); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(c.Keys(), []int{4, 1}) {
		t.Fatalf("keys after resize=%v", c.Keys())
	}
	if err := c.Resize(0); !errors.Is(err, ErrInvalidCapacity) {
		t.Fatal("invalid resize should fail")
	}
	assertValid(t, c)
}
func TestClearResetsEverything(t *testing.T) {
	c := mustCache(t, 2)
	c.Put(1, "a")
	c.Get(1)
	c.Get(9)
	c.Put(2, "b")
	c.Put(3, "c")
	c.Clear()
	if c.Len() != 0 || c.Statistics() != (Stats{}) {
		t.Fatal("clear did not reset cache")
	}
	assertValid(t, c)
}
func TestHitRate(t *testing.T) {
	c := mustCache(t, 2)
	c.Put(1, "a")
	c.Get(1)
	c.Get(2)
	if c.Statistics().HitRate != 50 {
		t.Fatalf("rate=%v", c.Statistics().HitRate)
	}
}
func TestGenericTypes(t *testing.T) {
	c, err := New[string, int](2)
	if err != nil {
		t.Fatal(err)
	}
	c.Put("answer", 42)
	if v, ok := c.Get("answer"); !ok || v != 42 {
		t.Fatal(v, ok)
	}
}
func TestRepeatedOperationsKeepInvariants(t *testing.T) {
	c := mustCache(t, 7)
	for i := 0; i < 2000; i++ {
		k := i % 13
		switch i % 5 {
		case 0:
			c.Put(k, "v")
		case 1:
			c.Get(k)
		case 2:
			c.Remove(k)
		case 3:
			c.Contains(k)
		case 4:
			c.Peek(k)
		}
		assertValid(t, c)
	}
}
func TestSafeCacheConcurrentAccess(t *testing.T) {
	c, err := NewSafe[int, int](32)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(seed int) {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				k := (i + seed) % 50
				c.Put(k, i)
				c.Get(k)
				c.Peek(k)
				c.Contains(k)
				if i%7 == 0 {
					c.Remove(k)
				}
			}
		}(g)
	}
	wg.Wait()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}
func BenchmarkGetHit(b *testing.B) {
	c, _ := New[int, int](256)
	for i := 0; i < 256; i++ {
		c.Put(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Get(i % 256)
	}
}
func BenchmarkPutEvict(b *testing.B) {
	c, _ := New[int, int](256)
	for i := 0; i < 256; i++ {
		c.Put(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Put(256+i, i)
	}
}

func TestLRUSnapshotsCapacityAndEmptyOldest(t *testing.T) {
	c := mustCache(t, 2)
	if c.Capacity() != 2 || c.Len() != 0 {
		t.Fatal("capacity/length mismatch")
	}
	if _, ok := c.RemoveOldest(); ok {
		t.Fatal("empty cache should not return an oldest item")
	}
	c.Put(1, "one")
	c.Put(2, "two")
	items := c.Items()
	if len(items) != 2 || items[0].Key != 1 || items[1].Key != 2 {
		t.Fatalf("Items=%v", items)
	}
	// Snapshot must not mutate the cache when callers modify the returned slice.
	items[0].Value = "changed"
	if v, _ := c.Peek(1); v != "one" {
		t.Fatal("Items did not return a detached snapshot")
	}
}

func TestSafeCachePublicMethods(t *testing.T) {
	c, err := NewSafe[int, string](2)
	if err != nil {
		t.Fatal(err)
	}
	if c.Capacity() != 2 || c.Len() != 0 {
		t.Fatal("initial safe cache state incorrect")
	}
	c.Put(1, "one")
	c.Put(2, "two")
	if !c.Contains(1) {
		t.Fatal("Contains failed")
	}
	if v, ok := c.Peek(1); !ok || v != "one" {
		t.Fatal("Peek failed")
	}
	if got := c.Keys(); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("Keys=%v", got)
	}
	if got := c.Items(); len(got) != 2 {
		t.Fatalf("Items=%v", got)
	}
	if err := c.Resize(1); err != nil {
		t.Fatal(err)
	}
	if c.Len() != 1 || c.Contains(1) || !c.Contains(2) {
		t.Fatal("SafeCache Resize did not evict LRU")
	}
	if _, ok := c.RemoveOldest(); !ok {
		t.Fatal("SafeCache RemoveOldest failed")
	}
	if c.Len() != 0 {
		t.Fatal("RemoveOldest did not empty cache")
	}
	if _, ok := c.Get(99); ok {
		t.Fatal("missing Get unexpectedly succeeded")
	}
	if c.Statistics().Misses != 1 {
		t.Fatal("Statistics did not report miss")
	}
	c.Put(3, "three")
	c.Clear()
	if c.Len() != 0 {
		t.Fatal("SafeCache Clear failed")
	}
	if err := c.Resize(0); !errors.Is(err, ErrInvalidCapacity) {
		t.Fatal("SafeCache should reject invalid resize")
	}
}
