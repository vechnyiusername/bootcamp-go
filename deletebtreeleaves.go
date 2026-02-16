package bootcamp

import (
	"bootcamp/btree"
)

func DeleteBtreeLeaves(b *btree.BTree) {
	deleteBtreeLeavesRecursive(b.Root)
}

func deleteBtreeLeavesRecursive(node *btree.BTreeNode) {
	if node == nil {
		return
	}
	if node.Left == node.Right {
		if node.Parent.Left == node {
			node.Parent.Left = nil
		}
		if node.Parent.Right == node {
			node.Parent.Right = nil
		}
		node.Value = 0
		node.Parent = nil
		return
	}
	deleteBtreeLeavesRecursive(node.Left)
	deleteBtreeLeavesRecursive(node.Right)
}
