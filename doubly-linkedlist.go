package main

import "fmt"

// Node represents a node in the doubly linked list
type Node struct {
    data int
    prev *Node
    next *Node
}

// DoublyLinkedList represents the list
type DoublyLinkedList struct {
    head *Node
    tail *Node
}

// Insert at the end
func (dll *DoublyLinkedList) Insert(data int) {
    newNode := &Node{data: data}

    if dll.head == nil {
        dll.head = newNode
        dll.tail = newNode
        return
    }

    newNode.prev = dll.tail
    dll.tail.next = newNode
    dll.tail = newNode
}

// Insert at the beginning
func (dll *DoublyLinkedList) InsertAtBeginning(data int) {
    newNode := &Node{data: data}

    if dll.head == nil {
        dll.head = newNode
        dll.tail = newNode
        return
    }

    newNode.next = dll.head
    dll.head.prev = newNode
    dll.head = newNode
}

// Delete a node by value (first occurrence)
func (dll *DoublyLinkedList) Delete(data int) {
    current := dll.head

    for current != nil {
        if current.data == data {
            if current.prev != nil {
                current.prev.next = current.next
            } else {
                dll.head = current.next
            }

            if current.next != nil {
                current.next.prev = current.prev
            } else {
                dll.tail = current.prev
            }

            return
        }

        current = current.next
    }
}

// Search for a value
func (dll *DoublyLinkedList) Search(data int) bool {
    current := dll.head

    for current != nil {
        if current.data == data {
            return true
        }
        current = current.next
    }

    return false
}

// Display from head to tail
func (dll *DoublyLinkedList) DisplayForward() {
    current := dll.head

    for current != nil {
        fmt.Printf("%d <-> ", current.data)
        current = current.next
    }

    fmt.Println("nil")
}

// Display from tail to head
func (dll *DoublyLinkedList) DisplayBackward() {
    current := dll.tail

    for current != nil {
        fmt.Printf("%d <-> ", current.data)
        current = current.prev
    }

    fmt.Println("nil")
}

func main() {
    dll := DoublyLinkedList{}

    // Insert elements
    dll.Insert(10)
    dll.Insert(20)
    dll.Insert(30)

    // Insert at beginning
    dll.InsertAtBeginning(5)

    fmt.Print("Forward: ")
    dll.DisplayForward()

    fmt.Print("Backward: ")
    dll.DisplayBackward()

    // Search
    fmt.Println("Search 20:", dll.Search(20))

    // Delete
    dll.Delete(20)

    fmt.Print("After deleting 20: ")
    dll.DisplayForward()
}
