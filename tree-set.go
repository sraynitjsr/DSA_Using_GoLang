package main

import "fmt"

type Node struct {
    val   int
    left  *Node
    right *Node
}

type TreeSet struct {
    root *Node
}

func (t *TreeSet) Add(val int) {
    t.root = insert(t.root, val)
}

func insert(root *Node, val int) *Node {
    if root == nil {
        return &Node{val: val}
    }

    if val < root.val {
        root.left = insert(root.left, val)
    } else if val > root.val {
        root.right = insert(root.right, val)
    }

    return root
}

func (t *TreeSet) Contains(val int) bool {
    curr := t.root

    for curr != nil {
        if curr.val == val {
            return true
        } else if val < curr.val {
            curr = curr.left
        } else {
            curr = curr.right
        }
    }

    return false
}

func (t *TreeSet) Remove(val int) {
    t.root = remove(t.root, val)
}

func remove(root *Node, val int) *Node {
    if root == nil {
        return nil
    }

    if val < root.val {
        root.left = remove(root.left, val)
    } else if val > root.val {
        root.right = remove(root.right, val)
    } else {
        if root.left == nil {
            return root.right
        }
        if root.right == nil {
            return root.left
        }

        min := root.right
        for min.left != nil {
            min = min.left
        }

        root.val = min.val
        root.right = remove(root.right, min.val)
    }

    return root
}

func (t *TreeSet) Print() {
    inorder(t.root)
    fmt.Println()
}

func inorder(root *Node) {
    if root == nil {
        return
    }

    inorder(root.left)
    fmt.Print(root.val, " ")
    inorder(root.right)
}

func main() {
    set := TreeSet{}

    set.Add(10)
    set.Add(5)
    set.Add(20)
    set.Add(15)
    set.Add(10)

    set.Print()

    fmt.Println(set.Contains(15))
    fmt.Println(set.Contains(100))

    set.Remove(10)
    set.Print()
}
