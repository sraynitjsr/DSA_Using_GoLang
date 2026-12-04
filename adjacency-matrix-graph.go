package main

import "fmt"

type Graph struct {
    vertices int
    matrix   [][]int
}

// Create graph
func NewGraph(vertices int) *Graph {
    matrix := make([][]int, vertices)

    for i := range matrix {
        matrix[i] = make([]int, vertices)
    }

    return &Graph{
        vertices: vertices,
        matrix:   matrix,
    }
}

// Add edge (Undirected Graph)
func (g *Graph) AddEdge(src, dest int) {
    if src < 0 || dest < 0 ||
        src >= g.vertices || dest >= g.vertices {
        panic("invalid vertex")
    }

    g.matrix[src][dest] = 1
    g.matrix[dest][src] = 1
}

// Remove edge
func (g *Graph) RemoveEdge(src, dest int) {
    if src < 0 || dest < 0 ||
        src >= g.vertices || dest >= g.vertices {
        panic("invalid vertex")
    }

    g.matrix[src][dest] = 0
    g.matrix[dest][src] = 0
}

// Display adjacency matrix
func (g *Graph) Display() {
    fmt.Println("Adjacency Matrix:")

    for i := 0; i < g.vertices; i++ {
        for j := 0; j < g.vertices; j++ {
            fmt.Print(g.matrix[i][j], " ")
        }
        fmt.Println()
    }
}

// Check whether edge exists
func (g *Graph) HasEdge(src, dest int) bool {
    if src < 0 || dest < 0 ||
        src >= g.vertices || dest >= g.vertices {
        return false
    }

    return g.matrix[src][dest] == 1
}

func main() {
    // Create graph with 4 vertices
    graph := NewGraph(4)

    // Add edges
    graph.AddEdge(0, 1)
    graph.AddEdge(0, 2)
    graph.AddEdge(1, 2)
    graph.AddEdge(2, 3)

    // Display graph
    graph.Display()

    // Check edge
    fmt.Println(
        "Edge between 0 and 1:",
        graph.HasEdge(0, 1),
    )

    // Remove edge
    graph.RemoveEdge(0, 1)

    fmt.Println("\nAfter removing edge 0-1:")
    graph.Display()
}
