package main

import "fmt"

// BTreeNode represents a B-Tree node
type BTreeNode struct {
    keys     []int
    children []*BTreeNode
    leaf     bool
}

// BTree structure
type BTree struct {
    root *BTreeNode
    t    int // Minimum degree
}

// Create a new B-Tree
func NewBTree(t int) *BTree {
    if t < 2 {
        panic("B-Tree minimum degree must be at least 2")
    }

    return &BTree{
        root: &BTreeNode{leaf: true},
        t:    t,
    }
}

// Search a key
func (tree *BTree) Search(key int) bool {
    return searchNode(tree.root, key) != nil
}

func searchNode(node *BTreeNode, key int) *BTreeNode {
    i := 0

    for i < len(node.keys) && key > node.keys[i] {
        i++
    }

    if i < len(node.keys) && node.keys[i] == key {
        return node
    }

    if node.leaf {
        return nil
    }

    return searchNode(node.children[i], key)
}

// Insert a key
func (tree *BTree) Insert(key int) {
    root := tree.root

    // Ignore duplicate keys
    if tree.Search(key) {
        return
    }

    // Root is full
    if len(root.keys) == 2*tree.t-1 {
        newRoot := &BTreeNode{
            leaf: false,
            children: []*BTreeNode{root},
        }

        tree.splitChild(newRoot, 0)
        tree.root = newRoot
    }

    tree.insertNonFull(tree.root, key)
}

// Insert into a non-full node
func (tree *BTree) insertNonFull(node *BTreeNode, key int) {
    i := len(node.keys) - 1

    if node.leaf {
        node.keys = append(node.keys, 0)

        for i >= 0 && key < node.keys[i] {
            node.keys[i+1] = node.keys[i]
            i--
        }

        node.keys[i+1] = key
        return
    }

    for i >= 0 && key < node.keys[i] {
        i--
    }

    i++

    if len(node.children[i].keys) == 2*tree.t-1 {
        tree.splitChild(node, i)

        if key > node.keys[i] {
            i++
        }
    }

    tree.insertNonFull(node.children[i], key)
}

// Split a full child node
func (tree *BTree) splitChild(parent *BTreeNode, i int) {
    t := tree.t
    fullChild := parent.children[i]

    newChild := &BTreeNode{
        leaf: fullChild.leaf,
    }

    // Move keys after the median
    newChild.keys = append(
        newChild.keys,
        fullChild.keys[t:]...,
    )

    // Promote median key to parent
    median := fullChild.keys[t-1]

    // Keep keys before median
    fullChild.keys = fullChild.keys[:t-1]

    // Split children if not a leaf
    if !fullChild.leaf {
        newChild.children = append(
            newChild.children,
            fullChild.children[t:]...,
        )

        fullChild.children = fullChild.children[:t]
    }

    // Add new child to parent
    parent.children = append(parent.children, nil)

    copy(
        parent.children[i+2:],
        parent.children[i+1:],
    )

    parent.children[i+1] = newChild

    // Add median key to parent
    parent.keys = append(parent.keys, 0)

    copy(
        parent.keys[i+1:],
        parent.keys[i:],
    )

    parent.keys[i] = median
}

// Inorder traversal
func (tree *BTree) Traverse() {
    traverseNode(tree.root)
    fmt.Println()
}

func traverseNode(node *BTreeNode) {
    i := 0

    for i < len(node.keys) {
        if !node.leaf {
            traverseNode(node.children[i])
        }

        fmt.Print(node.keys[i], " ")
        i++
    }

    if !node.leaf {
        traverseNode(node.children[i])
    }
}

func main() {
    tree := NewBTree(2)

    values := []int{
        10, 20, 5, 6, 12, 30, 7, 17,
    }

    // Insert values
    for _, value := range values {
        tree.Insert(value)
    }

    fmt.Print("B-Tree Traversal: ")
    tree.Traverse()

    // Search
    fmt.Println("Search 12:", tree.Search(12))
    fmt.Println("Search 25:", tree.Search(25))
}
