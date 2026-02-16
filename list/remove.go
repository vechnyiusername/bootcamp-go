package list

func (l *List) Remove(n *ListNode) {
	if n == nil {
		return
	}

	// Case 1: Node to be removed is the head
	if n == l.Head {
		l.Head = n.Next
		if l.Head != nil {
			l.Head.Prev = nil
		}
		n.Next = nil
		return
	}

	// Case 2: Node to be removed is the tail
	if n == l.Tail {
		l.Tail = n.Prev
		if l.Tail != nil {
			l.Tail.Next = nil
		}
		n.Prev = nil
		return
	}

	// Case 3: Node to be removed is in the middle
	prevNode := n.Prev
	nextNode := n.Next
	if prevNode != nil {
		prevNode.Next = nextNode
	}
	if nextNode != nil {
		nextNode.Prev = prevNode
	}
	n.Prev = nil
	n.Next = nil
}
