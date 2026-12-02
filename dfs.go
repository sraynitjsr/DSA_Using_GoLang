package main

import "fmt"

func DFS(graph map[int][]int, node int, visited map[int]bool) {
    // Mark current node as visited
    visited[node] = true

    fmt.Print(node, " ")

    // Visit all adjacent nodes
    for _, neighbor := range graph[node] {
        if !visited[neighbor] {
            DFS(graph, neighbor, visited)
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

    visited := make(map[int]bool)

    fmt.Print("DFS Traversal: ")
    DFS(graph, 1, visited)
}
