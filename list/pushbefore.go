package list

func (l *List) PushBefore(n *ListNode, v interface{}) {
	prev := n.Prev
	newNode := ListNode{Prev: nil, Next: n, Value: v}
	if prev != nil {
		prev.Next = &newNode
		newNode.Prev = prev
	}
	n.Prev = &newNode
	if n == l.Head {
		l.Head = &newNode
	}
}
