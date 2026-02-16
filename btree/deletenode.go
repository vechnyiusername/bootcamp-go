package btree

func (b *BTree) DeleteNode(value int) {
	b.Root = deleteNodeRecursive(b.Root, value)
}

func deleteNodeRecursive(node *BTreeNode, value int) *BTreeNode {
	findMin := func(node *BTreeNode) *BTreeNode {
		if node == nil {
			return nil
		}
		current := node
		for current.Left != nil {
			current = current.Left
		}
		return current
	}
	if node == nil {
		return nil
	}

	if value < node.Value {
		node.Left = deleteNodeRecursive(node.Left, value)
	} else if value > node.Value {
		node.Right = deleteNodeRecursive(node.Right, value)
	} else {
		if node.Left == nil {
			return node.Right
		} else if node.Right == nil {
			return node.Left
		}
		minRight := findMin(node.Right)
		node.Value = minRight.Value
		node.Right = deleteNodeRecursive(node.Right, minRight.Value)
	}

	return node
}
