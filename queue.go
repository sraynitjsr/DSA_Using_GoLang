package main

import "fmt"

type Queue struct {
    items []int
}

// Insert element
func (q *Queue) Enqueue(value int) {
    q.items = append(q.items, value)
}

// Remove element
func (q *Queue) Dequeue() int {
    if len(q.items) == 0 {
        return -1
    }

    value := q.items[0]
    q.items = q.items[1:]

    return value
}

// Get front element
func (q *Queue) Front() int {
    if len(q.items) == 0 {
        return -1
    }

    return q.items[0]
}

// Check empty
func (q *Queue) IsEmpty() bool {
    return len(q.items) == 0
}

// Display queue
func (q *Queue) Display() {
    fmt.Println(q.items)
}

func main() {
    q := Queue{}

    q.Enqueue(10)
    q.Enqueue(20)
    q.Enqueue(30)

    q.Display()

    fmt.Println("Front:", q.Front())
    fmt.Println("Dequeue:", q.Dequeue())

    q.Display()
}
