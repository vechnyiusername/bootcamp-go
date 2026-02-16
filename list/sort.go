package list

func (l *List) Sort(fn func(a *ListNode, b *ListNode) int) {
	l.Head = l.mergeSort(l.Head, fn)
	l.Tail = l.Head
	for l.Tail != nil && l.Tail.Next != nil {
		l.Tail = l.Tail.Next
	}
}

func (l *List) mergeSort(head *ListNode, fn func(a *ListNode, b *ListNode) int) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}

	middle := l.getMiddle(head)
	nextOfMiddle := middle.Next
	middle.Next = nil

	left := l.mergeSort(head, fn)
	right := l.mergeSort(nextOfMiddle, fn)

	sortedList := l.merge(left, right, fn)
	return sortedList
}

func (l *List) getMiddle(head *ListNode) *ListNode {
	if head == nil {
		return head
	}
	slow := head
	fast := head
	for fast.Next != nil && fast.Next.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}
	return slow
}

func (l *List) merge(left *ListNode, right *ListNode, fn func(a *ListNode, b *ListNode) int) *ListNode {
	dummy := &ListNode{}
	current := dummy

	for left != nil && right != nil {
		if fn(left, right) <= 0 {
			current.Next = left
			left.Prev = current
			left = left.Next
		} else {
			current.Next = right
			right.Prev = current
			right = right.Next
		}
		current = current.Next
	}

	if left != nil {
		current.Next = left
		left.Prev = current
	} else {
		current.Next = right
		right.Prev = current
	}

	return dummy.Next
}
