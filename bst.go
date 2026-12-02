package main

import "fmt"

// Node represents a BST node
type Node struct {
    Value int
    Left  *Node
    Right *Node
}

// Insert a value into BST
func Insert(root *Node, value int) *Node {
    if root == nil {
        return &Node{Value: value}
    }

    if value < root.Value {
        root.Left = Insert(root.Left, value)
    } else if value > root.Value {
        root.Right = Insert(root.Right, value)
    }

    return root
}

// Search for a value
func Search(root *Node, value int) bool {
    if root == nil {
        return false
    }

    if root.Value == value {
        return true
    }

    if value < root.Value {
        return Search(root.Left, value)
    }

    return Search(root.Right, value)
}

// Inorder Traversal (Left, Root, Right)
func Inorder(root *Node) {
    if root == nil {
        return
    }

    Inorder(root.Left)
    fmt.Print(root.Value, " ")
    Inorder(root.Right)
}

// Preorder Traversal (Root, Left, Right)
func Preorder(root *Node) {
    if root == nil {
        return
    }

    fmt.Print(root.Value, " ")
    Preorder(root.Left)
    Preorder(root.Right)
}

// Postorder Traversal (Left, Right, Root)
func Postorder(root *Node) {
    if root == nil {
        return
    }

    Postorder(root.Left)
    Postorder(root.Right)
    fmt.Print(root.Value, " ")
}

// Find minimum value
func FindMin(root *Node) *Node {
    if root == nil {
        return nil
    }

    for root.Left != nil {
        root = root.Left
    }

    return root
}

// Delete a node
func Delete(root *Node, value int) *Node {
    if root == nil {
        return nil
    }

    if value < root.Value {
        root.Left = Delete(root.Left, value)
    } else if value > root.Value {
        root.Right = Delete(root.Right, value)
    } else {
        // No left child
        if root.Left == nil {
            return root.Right
        }

        // No right child
        if root.Right == nil {
            return root.Left
        }

        // Two children
        minNode := FindMin(root.Right)
        root.Value = minNode.Value
        root.Right = Delete(root.Right, minNode.Value)
    }

    return root
}

func main() {
    var root *Node

    values := []int{50, 30, 70, 20, 40, 60, 80}

    for _, value := range values {
        root = Insert(root, value)
    }

    fmt.Print("Inorder: ")
    Inorder(root)

    fmt.Print("\nPreorder: ")
    Preorder(root)

    fmt.Print("\nPostorder: ")
    Postorder(root)

    fmt.Println("\nSearch 40:", Search(root, 40))

    root = Delete(root, 30)

    fmt.Print("After deleting 30: ")
    Inorder(root)
}
