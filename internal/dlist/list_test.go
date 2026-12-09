package dlist

import "testing"

func TestListOrderAndMove(t *testing.T) {
	var l List[int]
	a := l.PushBack(1)
	l.PushBack(2)
	l.PushBack(3)
	l.MoveToBack(a)
	if l.Front().Value != 2 || l.Back().Value != 1 || l.Len() != 3 {
		t.Fatal("move-to-back broke list order")
	}
	l.Remove(l.Front())
	if l.Len() != 2 || l.Front().Value != 3 {
		t.Fatal("remove broke list")
	}
	l.Clear()
	if l.Len() != 0 || l.Front() != nil || l.Back() != nil {
		t.Fatal("clear failed")
	}
}
