// Package dlist provides a small generic doubly linked list for the LRU core.
package dlist

type Node[T any] struct {
	Value      T
	prev, next *Node[T]
}
type List[T any] struct {
	head, tail *Node[T]
	length     int
}

func (l *List[T]) Len() int        { return l.length }
func (l *List[T]) Front() *Node[T] { return l.head }
func (l *List[T]) Back() *Node[T]  { return l.tail }
func (n *Node[T]) Next() *Node[T] {
	if n == nil {
		return nil
	}
	return n.next
}
func (n *Node[T]) Prev() *Node[T] {
	if n == nil {
		return nil
	}
	return n.prev
}
func (l *List[T]) PushBack(v T) *Node[T] {
	n := &Node[T]{Value: v, prev: l.tail}
	if l.tail != nil {
		l.tail.next = n
	} else {
		l.head = n
	}
	l.tail = n
	l.length++
	return n
}
func (l *List[T]) Remove(n *Node[T]) {
	if n == nil {
		return
	}
	if n.prev != nil {
		n.prev.next = n.next
	} else {
		l.head = n.next
	}
	if n.next != nil {
		n.next.prev = n.prev
	} else {
		l.tail = n.prev
	}
	n.prev = nil
	n.next = nil
	l.length--
}
func (l *List[T]) MoveToBack(n *Node[T]) {
	if n == nil || l.tail == n {
		return
	}
	l.Remove(n)
	if l.tail != nil {
		n.prev = l.tail
		l.tail.next = n
	} else {
		l.head = n
	}
	l.tail = n
	l.length++
}
func (l *List[T]) Clear() { l.head = nil; l.tail = nil; l.length = 0 }
