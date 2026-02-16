package list

func (l *List) Len() int {
	size := 0
	node := l.Head
	for node != nil {
		size++
		node = node.Next
	}
	return size
}
