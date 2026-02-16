package btree

func (b *BTree) PostOrderTraversal(fn func(n *BTreeNode)) {
	b.postOrderTraversalRecursive(b.Root, fn)
}

func (b *BTree) postOrderTraversalRecursive(node *BTreeNode, fn func(n *BTreeNode)) {
	if node == nil {
		return
	}

	b.postOrderTraversalRecursive(node.Left, fn)

	b.postOrderTraversalRecursive(node.Right, fn)
	fn(node)
}
