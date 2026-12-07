package main

import (
    "fmt"
    "math/rand"
)

type Node struct {
    key      int
    priority int
    left     *Node
    right    *Node
}

type Treap struct {
    root *Node
}

func rotateRight(root *Node) *Node {
    x := root.left
    root.left = x.right
    x.right = root
    return x
}

func rotateLeft(root *Node) *Node {
    x := root.right
    root.right = x.left
    x.left = root
    return x
}

func insert(root *Node, key int) *Node {
    if root == nil {
        return &Node{
            key:      key,
            priority: rand.Int(),
        }
    }

    if key < root.key {
        root.left = insert(root.left, key)

        if root.left.priority > root.priority {
            root = rotateRight(root)
        }
    } else if key > root.key {
        root.right = insert(root.right, key)

        if root.right.priority > root.priority {
            root = rotateLeft(root)
        }
    }

    return root
}

func search(root *Node, key int) bool {
    if root == nil {
        return false
    }

    if root.key == key {
        return true
    }

    if key < root.key {
        return search(root.left, key)
    }

    return search(root.right, key)
}

func inorder(root *Node) {
    if root == nil {
        return
    }

    inorder(root.left)
    fmt.Print(root.key, " ")
    inorder(root.right)
}

func (t *Treap) Insert(key int) {
    t.root = insert(t.root, key)
}

func (t *Treap) Search(key int) bool {
    return search(t.root, key)
}

func (t *Treap) Print() {
    inorder(t.root)
    fmt.Println()
}

func main() {
    t := Treap{}

    t.Insert(50)
    t.Insert(30)
    t.Insert(70)
    t.Insert(20)
    t.Insert(80)

    t.Print()

    fmt.Println(t.Search(70))
    fmt.Println(t.Search(100))
}
