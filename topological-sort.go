package main

import "fmt"

type Graph struct {
	n   int
	adj [][]int
}

func NewGraph(n int) *Graph {
	return &Graph{
		n:   n,
		adj: make([][]int, n),
	}
}

func (g *Graph) AddEdge(u, v int) {
	g.adj[u] = append(g.adj[u], v)
}

func (g *Graph) TopologicalSort() ([]int, bool) {
	indegree := make([]int, g.n)

	// Calculate indegree
	for u := 0; u < g.n; u++ {
		for _, v := range g.adj[u] {
			indegree[v]++
		}
	}

	// Initialize queue with zero-indegree vertices
	queue := make([]int, 0, g.n)

	for i := 0; i < g.n; i++ {
		if indegree[i] == 0 {
			queue = append(queue, i)
		}
	}

	result := make([]int, 0, g.n)

	// BFS
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		result = append(result, u)

		for _, v := range g.adj[u] {
			indegree[v]--

			if indegree[v] == 0 {
				queue = append(queue, v)
			}
		}
	}

	// Cycle detection
	if len(result) != g.n {
		return nil, false
	}

	return result, true
}

func main() {
	g := NewGraph(6)

	g.AddEdge(5, 2)
	g.AddEdge(5, 0)
	g.AddEdge(4, 0)
	g.AddEdge(4, 1)
	g.AddEdge(2, 3)
	g.AddEdge(3, 1)

	order, ok := g.TopologicalSort()

	if !ok {
		fmt.Println("Graph contains a cycle")
		return
	}

	fmt.Println("Topological Order:", order)
}
