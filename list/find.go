package list

func (l *List) Find(fn func(v interface{}) bool) *ListNode {
	node := l.Head

	for node != nil {
		if fn(node.Value) {
			return node
		}
		node = node.Next
	}
	return nil
}
