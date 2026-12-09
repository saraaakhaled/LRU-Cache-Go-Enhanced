package lru

// node is one element in the doubly linked recency list.
type node[K comparable, V any] struct {
	key   K
	value V
	prev  *node[K, V]
	next  *node[K, V]
}

// list stores entries from least recently used (front) to most recently used (back).
type list[K comparable, V any] struct {
	front *node[K, V]
	back  *node[K, V]
	len   int
}

func (l *list[K, V]) pushBack(entry *node[K, V]) {
	entry.prev = l.back
	entry.next = nil
	if l.back == nil {
		l.front = entry
	} else {
		l.back.next = entry
	}
	l.back = entry
	l.len++
}

func (l *list[K, V]) remove(entry *node[K, V]) {
	if entry.prev == nil {
		l.front = entry.next
	} else {
		entry.prev.next = entry.next
	}
	if entry.next == nil {
		l.back = entry.prev
	} else {
		entry.next.prev = entry.prev
	}
	entry.prev, entry.next = nil, nil
	l.len--
}

func (l *list[K, V]) moveToBack(entry *node[K, V]) {
	if l.back == entry {
		return
	}
	l.remove(entry)
	l.pushBack(entry)
}
