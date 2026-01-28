//go:build !solution

package treeiter

func DoInOrder[Node interface {
	Left() *Node
	Right() *Node
}](root *Node, visit func(*Node)) {
	if root == nil {
		return
	}

	var walk func(*Node)
	walk = func(cur *Node) {
		if cur == nil {
			return
		}
		left := (*cur).Left()
		if left != nil {
			walk(left)
		}
		visit(cur)
		right := (*cur).Right()
		if right != nil {
			walk(right)
		}
	}

	walk(root)
}
