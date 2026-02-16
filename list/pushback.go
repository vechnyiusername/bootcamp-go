package list

func (l *List) PushBack(v interface{}) {
	newNode := ListNode{Next: nil, Prev: nil, Value: v}
	if l.Head == nil {
		l.Head = &newNode
		l.Tail = &newNode
		return
	}
	prev := l.Tail
	l.Tail.Next = &newNode
	l.Tail = l.Tail.Next
	l.Tail.Prev = prev
}
