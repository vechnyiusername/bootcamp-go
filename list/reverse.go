package list

func (l *List) Reverse() {
	// a <-> b <-> c
	// c <-> b <-> a
	// a.Prev = a.Next
	// a.Next = a.Prev = nil
	// a <- b <- a -> nil
	// a <- b -> c
	// b.Prev = b.Next
	// b.Next = b.Prev
	// c <- b <-> a
	// b <- c -> nil
	// c.Prev = c.Next = nil
	// c.Next = c.Prev

	node := l.Head
	l.Tail = l.Head
	for node != nil {
		node.Prev, node.Next = node.Next, node.Prev
		l.Head = node
		node = node.Prev
	}
}
