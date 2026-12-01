package main

import "fmt"

const (
	RED   = true
	BLACK = false
)

type Node struct {
	data                 int
	color                bool
	left, right, parent  *Node
}

type RedBlackTree struct {
	root *Node
}

func newNode(data int) *Node {
	return &Node{
		data:  data,
		color: RED,
	}
}

func (t *RedBlackTree) Insert(data int) {
	node := newNode(data)
	var parent *Node
	current := t.root

	for current != nil {
		parent = current

		if data < current.data {
			current = current.left
		} else if data > current.data {
			current = current.right
		} else {
			return
		}
	}

	node.parent = parent

	if parent == nil {
		t.root = node
	} else if data < parent.data {
		parent.left = node
	} else {
		parent.right = node
	}

	t.fixInsert(node)
}

func (t *RedBlackTree) fixInsert(node *Node) {
	for node != t.root && node.parent.color == RED {
		parent := node.parent
		grandparent := parent.parent

		if parent == grandparent.left {
			uncle := grandparent.right

			if uncle != nil && uncle.color == RED {
				parent.color = BLACK
				uncle.color = BLACK
				grandparent.color = RED
				node = grandparent
			} else {
				if node == parent.right {
					node = parent
					t.leftRotate(node)
				}

				node.parent.color = BLACK
				node.parent.parent.color = RED
				t.rightRotate(node.parent.parent)
			}
		} else {
			uncle := grandparent.left

			if uncle != nil && uncle.color == RED {
				parent.color = BLACK
				uncle.color = BLACK
				grandparent.color = RED
				node = grandparent
			} else {
				if node == parent.left {
					node = parent
					t.rightRotate(node)
				}

				node.parent.color = BLACK
				node.parent.parent.color = RED
				t.leftRotate(node.parent.parent)
			}
		}
	}

	t.root.color = BLACK
}

func (t *RedBlackTree) leftRotate(x *Node) {
	y := x.right
	x.right = y.left

	if y.left != nil {
		y.left.parent = x
	}

	y.parent = x.parent

	if x.parent == nil {
		t.root = y
	} else if x == x.parent.left {
		x.parent.left = y
	} else {
		x.parent.right = y
	}

	y.left = x
	x.parent = y
}

func (t *RedBlackTree) rightRotate(y *Node) {
	x := y.left
	y.left = x.right

	if x.right != nil {
		x.right.parent = y
	}

	x.parent = y.parent

	if y.parent == nil {
		t.root = x
	} else if y == y.parent.left {
		y.parent.left = x
	} else {
		y.parent.right = x
	}

	x.right = y
	y.parent = x
}

func (t *RedBlackTree) Inorder() {
	inorderTraversal(t.root)
	fmt.Println()
}

func inorderTraversal(node *Node) {
	if node == nil {
		return
	}

	inorderTraversal(node.left)

	color := "BLACK"
	if node.color == RED {
		color = "RED"
	}

	fmt.Printf("%d(%s) ", node.data, color)

	inorderTraversal(node.right)
}

func (t *RedBlackTree) Display() {
	displayTree(t.root, "", true)
}

func displayTree(node *Node, indent string, last bool) {
	if node == nil {
		return
	}

	fmt.Print(indent)

	if last {
		fmt.Print("R----")
		indent += "     "
	} else {
		fmt.Print("L----")
		indent += "|    "
	}

	color := "BLACK"
	if node.color == RED {
		color = "RED"
	}

	fmt.Printf("%d(%s)\n", node.data, color)

	displayTree(node.left, indent, false)
	displayTree(node.right, indent, true)
}

func main() {
	tree := &RedBlackTree{}

	tree.Insert(10)
	tree.Insert(20)
	tree.Insert(30)
	tree.Insert(15)
	tree.Insert(25)
	tree.Insert(5)
	tree.Insert(1)

	fmt.Println("Inorder Traversal:")
	tree.Inorder()

	fmt.Println("\nRed Black Tree:")
	tree.Display()
}
