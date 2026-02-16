package list

func (l *List) RemoveIf(fn func(n *ListNode) bool) {
	node := l.Head

	for node != nil {
		if fn(node) {
			if node.Prev != nil {
				node = node.Prev
				l.Remove(node.Next)
			} else {
				if node.Next != nil {
					node = node.Next
					l.Remove(node.Prev)
				} else {
					l.Remove(node)
					break
				}
				continue
			}
		}
		node = node.Next
	}
}
