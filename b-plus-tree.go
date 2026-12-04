package main

import "fmt"

const MaxKeys = 3

// B+ Tree Node
type Node struct {
    keys     []int
    children []*Node
    next     *Node
    leaf     bool
}

// B+ Tree
type BPlusTree struct {
    root *Node
}

// Create B+ Tree
func NewBPlusTree() *BPlusTree {
    return &BPlusTree{
        root: &Node{
            leaf: true,
        },
    }
}

// Find the leaf node
func findLeaf(node *Node, key int) *Node {
    for !node.leaf {
        i := 0

        for i < len(node.keys) && key >= node.keys[i] {
            i++
        }

        node = node.children[i]
    }

    return node
}

// Search
func (tree *BPlusTree) Search(key int) bool {
    leaf := findLeaf(tree.root, key)

    for _, k := range leaf.keys {
        if k == key {
            return true
        }
    }

    return false
}

// Insert
func (tree *BPlusTree) Insert(key int) {
    root := tree.root

    if root.leaf {
        insertIntoLeaf(root, key)

        if len(root.keys) > MaxKeys {
            newRoot := &Node{
                leaf: false,
            }

            splitLeaf(root, newRoot)
            tree.root = newRoot
        }

        return
    }

    split := insertRecursive(root, key)

    if split != nil {
        newRoot := &Node{
            leaf: false,
            keys: []int{split.keys[0]},
            children: []*Node{
                root,
                split,
            },
        }

        tree.root = newRoot
    }
}

// Insert into leaf
func insertIntoLeaf(leaf *Node, key int) {
    i := 0

    for i < len(leaf.keys) && leaf.keys[i] < key {
        i++
    }

    if i < len(leaf.keys) && leaf.keys[i] == key {
        return
    }

    leaf.keys = append(leaf.keys, 0)
    copy(leaf.keys[i+1:], leaf.keys[i:])
    leaf.keys[i] = key
}

// Recursive insertion
func insertRecursive(node *Node, key int) *Node {
    if node.leaf {
        insertIntoLeaf(node, key)

        if len(node.keys) > MaxKeys {
            return splitLeaf(node, nil)
        }

        return nil
    }

    i := 0

    for i < len(node.keys) && key >= node.keys[i] {
        i++
    }

    split := insertRecursive(node.children[i], key)

    if split == nil {
        return nil
    }

    separator := split.keys[0]

    node.keys = append(node.keys, 0)
    copy(node.keys[i+1:], node.keys[i:])
    node.keys[i] = separator

    node.children = append(node.children, nil)
    copy(node.children[i+2:], node.children[i+1:])
    node.children[i+1] = split

    if len(node.keys) > MaxKeys {
        return splitInternal(node)
    }

    return nil
}

// Split leaf node
func splitLeaf(leaf *Node, parent *Node) *Node {
    mid := (len(leaf.keys) + 1) / 2

    newLeaf := &Node{
        leaf: true,
        keys: append([]int{}, leaf.keys[mid:]...),
    }

    leaf.keys = leaf.keys[:mid]

    newLeaf.next = leaf.next
    leaf.next = newLeaf

    if parent != nil {
        parent.keys = append(parent.keys, newLeaf.keys[0])
        parent.children = []*Node{leaf, newLeaf}
        return nil
    }

    return newLeaf
}

// Split internal node
func splitInternal(node *Node) *Node {
    mid := len(node.keys) / 2

    newNode := &Node{
        leaf: false,
        keys: append([]int{}, node.keys[mid+1:]...),
        children: append([]*Node{}, node.children[mid+1:]...),
    }

    node.keys = node.keys[:mid]
    node.children = node.children[:mid+1]

    return newNode
}

// Display all keys using linked leaves
func (tree *BPlusTree) Display() {
    node := tree.root

    for !node.leaf {
        node = node.children[0]
    }

    for node != nil {
        fmt.Print(node.keys, " -> ")
        node = node.next
    }

    fmt.Println("nil")
}

// Range search
func (tree *BPlusTree) RangeSearch(start, end int) []int {
    result := []int{}

    leaf := findLeaf(tree.root, start)

    for leaf != nil {
        for _, key := range leaf.keys {
            if key >= start && key <= end {
                result = append(result, key)
            }

            if key > end {
                return result
            }
        }

        leaf = leaf.next
    }

    return result
}

func main() {
    tree := NewBPlusTree()

    values := []int{
        10, 20, 5, 6, 12, 30, 7, 17,
        25, 40, 50, 60, 15, 35,
    }

    // Insert keys
    for _, value := range values {
        tree.Insert(value)
    }

    fmt.Print("B+ Tree Leaves: ")
    tree.Display()

    // Search
    fmt.Println("Search 20:", tree.Search(20))
    fmt.Println("Search 99:", tree.Search(99))

    // Range search
    fmt.Println("Range 10 to 30:",
        tree.RangeSearch(10, 30))
}
