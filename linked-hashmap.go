package main

import "fmt"

type Node struct {
    key   int
    value int
    prev  *Node
    next  *Node
}

type LinkedHashMap struct {
    mp   map[int]*Node
    head *Node
    tail *Node
}

// Initialize
func Constructor() LinkedHashMap {
    return LinkedHashMap{
        mp: make(map[int]*Node),
    }
}

// Insert or Update
func (l *LinkedHashMap) Put(key, value int) {

    // Update existing key
    if node, exists := l.mp[key]; exists {
        node.value = value
        return
    }

    node := &Node{
        key:   key,
        value: value,
    }

    l.mp[key] = node

    // First node
    if l.head == nil {
        l.head = node
        l.tail = node
        return
    }

    // Insert at tail
    l.tail.next = node
    node.prev = l.tail
    l.tail = node
}

// Get value
func (l *LinkedHashMap) Get(key int) (int, bool) {

    node, exists := l.mp[key]

    if !exists {
        return 0, false
    }

    return node.value, true
}

// Remove key
func (l *LinkedHashMap) Remove(key int) {

    node, exists := l.mp[key]

    if !exists {
        return
    }

    if node.prev != nil {
        node.prev.next = node.next
    } else {
        l.head = node.next
    }

    if node.next != nil {
        node.next.prev = node.prev
    } else {
        l.tail = node.prev
    }

    delete(l.mp, key)
}

// Display insertion order
func (l *LinkedHashMap) Display() {

    current := l.head

    for current != nil {
        fmt.Printf("%d:%d ", current.key, current.value)
        current = current.next
    }

    fmt.Println()
}

func main() {

    lhm := Constructor()

    lhm.Put(1, 100)
    lhm.Put(2, 200)
    lhm.Put(3, 300)

    fmt.Print("LinkedHashMap: ")
    lhm.Display()

    value, exists := lhm.Get(2)

    if exists {
        fmt.Println("Get 2:", value)
    }

    // Update existing key
    lhm.Put(2, 250)

    // Remove key
    lhm.Remove(1)

    fmt.Print("After update and delete: ")
    lhm.Display()
}
