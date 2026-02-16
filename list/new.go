package list

type ListNode struct {
	Prev  *ListNode
	Next  *ListNode
	Value interface{}
}

type List struct {
	Head, Tail *ListNode
}

func NewList() *List {
	return &List{Head: nil, Tail: nil}
}
