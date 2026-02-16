package btree

func (b *BTree) Clone() *BTree {
	newBTree := NewBTree()

	b.PreOrderTraversal(func(n *BTreeNode) { newBTree.ReplaceOrInsert(n.Value) })
	return newBTree
}
