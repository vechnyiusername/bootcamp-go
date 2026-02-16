package bootcamp

import (
	"bootcamp/btree"
)

func IsBalancedBtree(b *btree.BTree) bool {
	return isBalancedBtreeRecursive(b.Root) != -1
}

func isBalancedBtreeRecursive(node *btree.BTreeNode) int {
	if node == nil {
		return 0
	}

	leftHeight := isBalancedBtreeRecursive(node.Left)
	if leftHeight == -1 {
		return -1
	}

	rightHeight := isBalancedBtreeRecursive(node.Right)
	if rightHeight == -1 {
		return -1
	}

	if abs(leftHeight-rightHeight) > 1 {
		return -1
	}

	return max(leftHeight, rightHeight) + 1
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func max(x, y int) int {
	if x > y {
		return x
	}
	return y
}
