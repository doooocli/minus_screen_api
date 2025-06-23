package linkedlist

type Element[T any] struct {
	next, prev *Element[T]
	list       *LinkedList[T]
	Value      T
}

func (e *Element[T]) Next() *Element[T] {
	if p := e.next; e.list != nil && p != &e.list.root {
		return p
	}
	return nil
}

func (e *Element[T]) Prev() *Element[T] {
	if p := e.prev; e.list != nil && p != &e.list.root {
		return p
	}
	return nil
}

type LinkedList[T any] struct {
	root Element[T]
	len  int
}

// Init initializes or clears list l.
func (l *LinkedList[T]) Init() *LinkedList[T] {
	l.root.next = &l.root
	l.root.prev = &l.root
	l.len = 0
	return l
}

// New returns an initialized list.
func New[T any]() *LinkedList[T] { return new(LinkedList[T]).Init() }

func (l *LinkedList[T]) Len() int { return l.len }

func (l *LinkedList[T]) Front() *Element[T] {
	if l.len == 0 {
		return nil
	}
	return l.root.next
}

func (l *LinkedList[T]) Back() *Element[T] {
	if l.len == 0 {
		return nil
	}
	return l.root.prev
}

func (l *LinkedList[T]) lazyInit() {
	if l.root.next == nil {
		l.Init()
	}
}

// insert inserts e after at, increments l.len, and returns e.
func (l *LinkedList[T]) insert(e, at *Element[T]) *Element[T] {
	l.lazyInit()
	e.prev = at
	e.next = at.next
	e.prev.next = e
	e.next.prev = e
	e.list = l
	l.len++
	return e
}

func (l *LinkedList[T]) insertValue(v T, at *Element[T]) *Element[T] {
	return l.insert(&Element[T]{Value: v}, at)
}

// remove removes e from its list, decrements l.len
func (l *LinkedList[T]) remove(e *Element[T]) {
	e.prev.next = e.next
	e.next.prev = e.prev
	e.next = nil // avoid memory leaks
	e.prev = nil // avoid memory leaks
	e.list = nil
	l.len--
}

// move moves e to next to at.
func (l *LinkedList[T]) move(e, at *Element[T]) {
	if e == at {
		return
	}
	e.prev.next = e.next
	e.next.prev = e.prev

	e.prev = at
	e.next = at.next
	e.prev.next = e
	e.next.prev = e
}

func (l *LinkedList[T]) Remove(e *Element[T]) T {
	if e.list == l {
		l.remove(e)
	}
	return e.Value
}

func (l *LinkedList[T]) PushFront(v T) *Element[T] {
	return l.insertValue(v, &l.root)
}

func (l *LinkedList[T]) PushBack(v T) *Element[T] {
	return l.insertValue(v, l.root.prev)
}

func (l *LinkedList[T]) InsertBefore(v T, mark *Element[T]) *Element[T] {
	if mark.list != l {
		return nil
	}
	return l.insertValue(v, mark.prev)
}

func (l *LinkedList[T]) InsertAfter(v T, mark *Element[T]) *Element[T] {
	if mark.list != l {
		return nil
	}
	return l.insertValue(v, mark)
}

func (e *Element[T]) InsertFront(v T) *Element[T] {
	l := e.list
	if l == nil {
		return nil
	}
	return l.insertValue(v, e.prev)
}

func (e *Element[T]) InsertBack(v T) *Element[T] {
	l := e.list
	if l == nil {
		return nil
	}
	return l.insertValue(v, e)
}

func (l *LinkedList[T]) MoveToFront(e *Element[T]) {
	if e.list != l || l.root.next == e {
		return
	}
	l.move(e, &l.root)
}

func (l *LinkedList[T]) MoveToBack(e *Element[T]) {
	if e.list != l || l.root.prev == e {
		return
	}
	l.move(e, l.root.prev)
}

func (e *Element[T]) MoveToFront() {
	l := e.list
	if l == nil || l.root.next == e {
		return
	}
	l.move(e, &l.root)
}

func (e *Element[T]) MoveToBack() {
	l := e.list
	if l == nil || l.root.prev == e {
		return
	}
	l.move(e, l.root.prev)
}

func (l *LinkedList[T]) MoveBefore(e, mark *Element[T]) {
	if e.list != l || e == mark || mark.list != l {
		return
	}
	l.move(e, mark.prev)
}

func (l *LinkedList[T]) MoveAfter(e, mark *Element[T]) {
	if e.list != l || e == mark || mark.list != l {
		return
	}
	l.move(e, mark)
}

func (e *Element[T]) MoveBefore(mark *Element[T]) {
	if e.list == nil || e.list != mark.list || e == mark {
		return
	}
	e.list.move(e, mark.prev)
}

func (e *Element[T]) MoveAfter(mark *Element[T]) {
	if e.list == nil || e.list != mark.list || e == mark {
		return
	}
	e.list.move(e, mark)
}

func (l *LinkedList[T]) PushBackList(other *LinkedList[T]) {
	l.lazyInit()
	for i, e := other.Len(), other.Front(); i > 0; i, e = i-1, e.Next() {
		l.insertValue(e.Value, l.root.prev)
	}
}

func (l *LinkedList[T]) PushFrontList(other *LinkedList[T]) {
	l.lazyInit()
	for i, e := other.Len(), other.Back(); i > 0; i, e = i-1, e.Prev() {
		l.insertValue(e.Value, &l.root)
	}
}
