package list

func (l *List) PushBackLists(lists ...*List) {
	for _, list := range lists {
		node := list.Head
		for node != nil {
			l.PushBack(node.Value)
			node = node.Next
		}
	}
}
