package list

func (l *List) ForEach(fn func(n *ListNode)) {
	node := l.Head

	for node != nil {
		fn(node)
		node = node.Next
	}
}
