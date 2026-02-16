package list

func (l *List) PushFront(v interface{}) {
	newNode := ListNode{Next: l.Head, Value: v}
	if l.Head == nil {
		l.Head = &newNode
		l.Tail = &newNode
		return
	}
	l.Head = &newNode
}
