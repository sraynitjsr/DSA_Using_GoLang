package main

import "fmt"

func BFS(graph map[int][]int, start int) {
    visited := make(map[int]bool)

    // Initialize queue
    queue := []int{start}
    visited[start] = true

    for len(queue) > 0 {
        // Remove first element
        node := queue[0]
        queue = queue[1:]

        fmt.Print(node, " ")

        // Visit adjacent nodes
        for _, neighbor := range graph[node] {
            if !visited[neighbor] {
                visited[neighbor] = true
                queue = append(queue, neighbor)
            }
        }
    }
}

func main() {
    graph := map[int][]int{
        1: {2, 3},
        2: {1, 4, 5},
        3: {1, 6},
        4: {2},
        5: {2, 6},
        6: {3, 5},
    }

    fmt.Print("BFS Traversal: ")
    BFS(graph, 1)
}
