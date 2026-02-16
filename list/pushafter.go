package list

func (l *List) PushAfter(n *ListNode, v interface{}) {
	next := n.Next
	newNode := ListNode{Prev: n, Next: nil, Value: v}
	if next != nil {
		next.Prev = &newNode
		newNode.Next = next
	}
	n.Next = &newNode
}
