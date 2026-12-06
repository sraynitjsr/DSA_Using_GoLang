package main

import "fmt"

type Node struct {
    data int
    next *Node
}

type CircularLinkedList struct {
    head *Node
}

func (list *CircularLinkedList) Insert(data int) {
    newNode := &Node{data: data}

    if list.head == nil {
        list.head = newNode
        newNode.next = newNode
        return
    }

    temp := list.head

    for temp.next != list.head {
        temp = temp.next
    }

    temp.next = newNode
    newNode.next = list.head
}

func (list *CircularLinkedList) Delete(data int) {
    if list.head == nil {
        return
    }

    curr := list.head
    var prev *Node

    for {
        if curr.data == data {
            if curr == list.head && curr.next == list.head {
                list.head = nil
                return
            }

            if curr == list.head {
                last := list.head

                for last.next != list.head {
                    last = last.next
                }

                list.head = curr.next
                last.next = list.head
            } else {
                prev.next = curr.next
            }

            return
        }

        prev = curr
        curr = curr.next

        if curr == list.head {
            break
        }
    }
}

func (list *CircularLinkedList) Search(data int) bool {
    if list.head == nil {
        return false
    }

    temp := list.head

    for {
        if temp.data == data {
            return true
        }

        temp = temp.next

        if temp == list.head {
            break
        }
    }

    return false
}

func (list *CircularLinkedList) Display() {
    if list.head == nil {
        fmt.Println("List is empty")
        return
    }

    temp := list.head

    for {
        fmt.Print(temp.data, " -> ")
        temp = temp.next

        if temp == list.head {
            break
        }
    }

    fmt.Println("(head)")
}

func main() {
    list := CircularLinkedList{}

    list.Insert(10)
    list.Insert(20)
    list.Insert(30)
    list.Insert(40)

    fmt.Println("Circular Linked List:")
    list.Display()

    fmt.Println("Search 30:", list.Search(30))
    fmt.Println("Search 50:", list.Search(50))

    list.Delete(20)

    fmt.Println("After deleting 20:")
    list.Display()

    list.Delete(10)

    fmt.Println("After deleting 10:")
    list.Display()
}
