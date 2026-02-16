package btree

func (b *BTree) Clear() {
	b.clearRecursive(b.Root)

	b.Root = nil
}

func (b *BTree) clearRecursive(node *BTreeNode) {
	if node == nil {
		return
	}

	b.clearRecursive(node.Left)
	b.clearRecursive(node.Right)

	node.Parent = nil
	node.Left = nil
	node.Right = nil
	node.Value = 0
}
