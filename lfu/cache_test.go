package lfu

import (
	"reflect"
	"testing"
)

func newTest(t *testing.T, n int) *Cache[int, string] {
	t.Helper()
	c, e := New[int, string](n)
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func TestLFUEvictsLowestFrequency(t *testing.T) {
	c := newTest(t, 3)
	c.Put(1, "a")
	c.Put(2, "b")
	c.Put(3, "c")
	c.Get(1)
	c.Get(1)
	c.Get(2)
	c.Put(4, "d")
	if c.Contains(3) || !c.Contains(1) || !c.Contains(2) || !c.Contains(4) {
		t.Fatalf("wrong LFU eviction: %+v", c.Items())
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}
func TestLFUTieBreaksByLRU(t *testing.T) {
	c := newTest(t, 2)
	c.Put(1, "a")
	c.Put(2, "b")
	c.Get(1)
	c.Get(2)
	// Both have frequency 2; key 1 was touched before key 2, so key 1 is older.
	c.Put(3, "c")
	if c.Contains(1) || !c.Contains(2) {
		t.Fatalf("LRU tie-break failed: %+v", c.Items())
	}
}
func TestLFUUpdateIncreasesFrequency(t *testing.T) {
	c := newTest(t, 2)
	c.Put(1, "a")
	c.Put(2, "b")
	c.Put(1, "updated")
	c.Put(3, "c")
	if c.Contains(2) || !c.Contains(1) {
		t.Fatal("updating key should increase its frequency")
	}
}
func TestLFUResizeAndRemove(t *testing.T) {
	c := newTest(t, 4)
	for i := 1; i <= 4; i++ {
		c.Put(i, "v")
	}
	c.Get(4)
	c.Get(3)
	if !c.Remove(2) {
		t.Fatal("remove failed")
	}
	if err := c.Resize(1); err != nil {
		t.Fatal(err)
	}
	if c.Len() != 1 || !c.Contains(3) {
		t.Fatalf("resize result=%v", c.Items())
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}
func TestLFUClearAndStats(t *testing.T) {
	c := newTest(t, 2)
	c.Put(1, "a")
	c.Get(1)
	c.Get(2)
	c.Put(3, "c")
	c.Clear()
	if c.Len() != 0 || c.Statistics() != (Stats{}) {
		t.Fatal("clear failed")
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}
func TestLFUItemsFrequencyOrder(t *testing.T) {
	c := newTest(t, 3)
	c.Put(1, "a")
	c.Put(2, "b")
	c.Put(3, "c")
	c.Get(2)
	c.Get(2)
	items := c.Items()
	keys := []int{}
	for _, e := range items {
		keys = append(keys, e.Key)
	}
	if !reflect.DeepEqual(keys, []int{1, 3, 2}) {
		t.Fatalf("frequency order=%v", keys)
	}
}
func BenchmarkLFUGetHit(b *testing.B) {
	c, _ := New[int, int](256)
	for i := 0; i < 256; i++ {
		c.Put(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Get(i % 256)
	}
}
func BenchmarkLFUPutEvict(b *testing.B) {
	c, _ := New[int, int](256)
	for i := 0; i < 256; i++ {
		c.Put(i, i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Put(256+i, i)
	}
}

func TestLFURecomputesMinimumFrequencyAcrossGaps(t *testing.T) {
	c := newTest(t, 3)
	c.Put(1, "one")
	c.Put(2, "two")
	c.Put(3, "three")
	c.Get(2)
	c.Get(2) // key 2 has frequency 3
	c.Get(3)
	c.Get(3)
	c.Get(3)
	c.Get(3) // key 3 has frequency 5

	// Moving the only frequency-1 node must set minFreq to 2, not 2 by
	// blind increment when there may be gaps in the frequency buckets.
	c.Get(1)
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	c.Put(4, "four") // key 1 (frequency 2) is now the least frequent
	if c.Contains(1) || !c.Contains(2) || !c.Contains(3) || !c.Contains(4) {
		t.Fatalf("wrong eviction after min-frequency change: %+v", c.Items())
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestLFURecomputesMinimumAfterRemoveOldest(t *testing.T) {
	c := newTest(t, 3)
	c.Put(1, "one")
	c.Put(2, "two")
	c.Put(3, "three")
	c.Get(2)
	c.Get(2)
	c.Get(3)
	c.Get(3)
	c.Get(3)
	if e, ok := c.RemoveOldest(); !ok || e.Key != 1 {
		t.Fatalf("removed %+v, %v", e, ok)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if e, ok := c.RemoveOldest(); !ok || e.Key != 2 {
		t.Fatalf("next removed %+v, %v; want key 2", e, ok)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestLFUAPIAndEmptyStatistics(t *testing.T) {
	if _, err := New[int, string](0); err == nil {
		t.Fatal("expected invalid capacity error")
	}
	c := newTest(t, 2)
	if c.Capacity() != 2 || c.Len() != 0 {
		t.Fatal("capacity/length mismatch")
	}
	if _, ok := c.Peek(1); ok {
		t.Fatal("Peek on empty cache should miss")
	}
	if c.Statistics().HitRate != 0 {
		t.Fatal("empty hit rate should be zero")
	}
	c.Put(1, "one")
	if v, ok := c.Peek(1); !ok || v != "one" {
		t.Fatal("Peek failed")
	}
	if err := c.Resize(0); err == nil {
		t.Fatal("invalid resize should fail")
	}
	if c.Remove(99) {
		t.Fatal("Remove missing key should return false")
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}
