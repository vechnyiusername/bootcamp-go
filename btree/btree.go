package btree

type BTree struct {
	Root *BTreeNode
}

type BTreeNode struct {
	Parent      *BTreeNode
	Left, Right *BTreeNode
	Value       int
}

func NewBTree() *BTree {
	return &BTree{Root: nil}
}

func (b *BTree) ReplaceOrInsert(v int) {
	if b.Root == nil {
		b.Root = &BTreeNode{Parent: nil, Left: nil, Right: nil, Value: v}
		return
	}

	node := b.Root
	parent := (*BTreeNode)(nil)

	// Traverse the tree to find the correct position for insertion
	for node != nil {
		parent = node
		if node.Value > v {
			node = node.Left
		} else if node.Value < v {
			node = node.Right
		} else {
			// Value already exists, replace it (or do nothing)
			return
		}
	}

	// Create the new node
	newNode := &BTreeNode{Parent: parent, Left: nil, Right: nil, Value: v}

	// Insert it as a child of the parent
	if parent.Value > v {
		parent.Left = newNode
	} else {
		parent.Right = newNode
	}
}

// /app
// === RUN   TestNewBTree
// input:[]int{203, 120, 102, 281, 293, 257, 281, 106, 0, 193}
// actual:"[203 L:[120 L:[102 L:[0] R:[106]] R:[193]] R:[281 L:[257] R:[293 L:[281] R:[None]]]]"
// expected:"[203 L:[120 L:[102 L:[0] R:[106]] R:[193]] R:[281 L:[257] R:[293]]]"
// --- FAIL: TestNewBTree (0.00s)
// FAIL
// FAIL	test/tests/new_btree	0.001s
// FAIL
