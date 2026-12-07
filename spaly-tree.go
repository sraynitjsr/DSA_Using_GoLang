package main

import "fmt"

type Node struct {
    key   int
    left  *Node
    right *Node
}

type SplayTree struct {
    root *Node
}

func rotateRight(x *Node) *Node {
    y := x.left
    x.left = y.right
    y.right = x
    return y
}

func rotateLeft(x *Node) *Node {
    y := x.right
    x.right = y.left
    y.left = x
    return y
}

func splay(root *Node, key int) *Node {
    if root == nil || root.key == key {
        return root
    }

    if key < root.key {
        if root.left == nil {
            return root
        }

        if key < root.left.key {
            root.left.left = splay(root.left.left, key)
            root = rotateRight(root)
        } else if key > root.left.key {
            root.left.right = splay(root.left.right, key)

            if root.left.right != nil {
                root.left = rotateLeft(root.left)
            }
        }

        if root.left == nil {
            return root
        }

        return rotateRight(root)
    }

    if root.right == nil {
        return root
    }

    if key > root.right.key {
        root.right.right = splay(root.right.right, key)
        root = rotateLeft(root)
    } else if key < root.right.key {
        root.right.left = splay(root.right.left, key)

        if root.right.left != nil {
            root.right = rotateRight(root.right)
        }
    }

    if root.right == nil {
        return root
    }

    return rotateLeft(root)
}

func (t *SplayTree) Insert(key int) {
    if t.root == nil {
        t.root = &Node{key: key}
        return
    }

    t.root = splay(t.root, key)

    if t.root.key == key {
        return
    }

    node := &Node{key: key}

    if key < t.root.key {
        node.left = t.root.left
        node.right = t.root
        t.root.left = nil
    } else {
        node.right = t.root.right
        node.left = t.root
        t.root.right = nil
    }

    t.root = node
}

func (t *SplayTree) Search(key int) bool {
    t.root = splay(t.root, key)
    return t.root != nil && t.root.key == key
}

func (t *SplayTree) Delete(key int) {
    if t.root == nil {
        return
    }

    t.root = splay(t.root, key)

    if t.root.key != key {
        return
    }

    if t.root.left == nil {
        t.root = t.root.right
        return
    }

    right := t.root.right
    left := splay(t.root.left, key)
    left.right = right

    t.root = left
}

func inorder(root *Node) {
    if root == nil {
        return
    }

    inorder(root.left)
    fmt.Print(root.key, " ")
    inorder(root.right)
}

func (t *SplayTree) Print() {
    inorder(t.root)
    fmt.Println()
}

func main() {
    tree := SplayTree{}

    tree.Insert(10)
    tree.Insert(20)
    tree.Insert(30)
    tree.Insert(40)
    tree.Insert(50)

    tree.Print()

    fmt.Println(tree.Search(30))
    fmt.Println("Root:", tree.root.key)

    tree.Delete(30)

    tree.Print()
}
