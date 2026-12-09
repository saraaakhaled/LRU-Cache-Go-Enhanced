package lru

import "sync"

// SafeCache serializes access to a Cache and is safe for concurrent goroutines.
// Its API mirrors the commonly used Cache operations.
type SafeCache[K comparable, V any] struct {
	mu    sync.RWMutex
	cache *Cache[K, V]
}

func NewSafe[K comparable, V any](capacity int) (*SafeCache[K, V], error) {
	cache, err := New[K, V](capacity)
	if err != nil {
		return nil, err
	}
	return &SafeCache[K, V]{cache: cache}, nil
}

func (s *SafeCache[K, V]) Put(key K, value V) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache.Put(key, value)
}
func (s *SafeCache[K, V]) Get(key K) (V, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cache.Get(key)
}
func (s *SafeCache[K, V]) Peek(key K) (V, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cache.Peek(key)
}
func (s *SafeCache[K, V]) Contains(key K) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cache.Contains(key)
}
func (s *SafeCache[K, V]) Remove(key K) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cache.Remove(key)
}
func (s *SafeCache[K, V]) Resize(capacity int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cache.Resize(capacity)
}
func (s *SafeCache[K, V]) RemoveOldest() (Entry[K, V], bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cache.RemoveOldest()
}
func (s *SafeCache[K, V]) Items() []Entry[K, V] {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cache.Items()
}
func (s *SafeCache[K, V]) Keys() []K {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cache.Keys()
}
func (s *SafeCache[K, V]) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cache.Len()
}
func (s *SafeCache[K, V]) Capacity() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cache.Capacity()
}
func (s *SafeCache[K, V]) Statistics() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cache.Statistics()
}
func (s *SafeCache[K, V]) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache.Clear()
}
func (s *SafeCache[K, V]) Validate() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cache.Validate()
}
