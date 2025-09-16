package core

import (
	"fmt"
)

// NewGraph crea un nuevo grafo
func NewGraph(concurrency int) *Graph {
	if concurrency <= 0 {
		concurrency = 1
	}

	return &Graph{
		nodes:       make(map[string]Node),
		edges:       make(map[string][]string),
		concurrency: concurrency,
	}
}

// AddNode añade un nodo al grafo
func (g *Graph) AddNode(node Node) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if _, exists := g.nodes[node.ID()]; exists {
		return fmt.Errorf("node %s already exists", node.ID())
	}

	g.nodes[node.ID()] = node
	g.edges[node.ID()] = make([]string, 0)

	return nil
}

// AddEdge añade una arista entre dos nodos
func (g *Graph) AddEdge(from, to string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if _, exists := g.nodes[from]; !exists {
		return fmt.Errorf("source node %s does not exist", from)
	}
	if _, exists := g.nodes[to]; !exists {
		return fmt.Errorf("target node %s does not exist", to)
	}

	g.edges[from] = append(g.edges[from], to)
	return nil
}

// GetNodes retorna todos los nodos del grafo
func (g *Graph) GetNodes() map[string]Node {
	g.mu.RLock()
	defer g.mu.RUnlock()

	nodes := make(map[string]Node)
	for k, v := range g.nodes {
		nodes[k] = v
	}
	return nodes
}

// GetEdges retorna todas las aristas del grafo
func (g *Graph) GetEdges() map[string][]string {
	g.mu.RLock()
	defer g.mu.RUnlock()

	edges := make(map[string][]string)
	for k, v := range g.edges {
		edges[k] = make([]string, len(v))
		copy(edges[k], v)
	}
	return edges
}

// Concurrency retorna el nivel de concurrencia configurado
func (g *Graph) Concurrency() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.concurrency
}