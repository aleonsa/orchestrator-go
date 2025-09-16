package core

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// NewOrchestrator crea un nuevo orquestador
func NewOrchestrator(graph *Graph) *Orchestrator {
	return &Orchestrator{graph: graph}
}

// Execute ejecuta el grafo con el estado dado
func (o *Orchestrator) Execute(ctx context.Context, state *State) (*ExecutionResult, error) {
	startTime := time.Now()

	result := &ExecutionResult{
		Success:       true,
		ExecutedNodes: make([]string, 0),
		FailedNodes:   make([]string, 0),
		Events:        make([]Event, 0),
	}

	// Ordenamiento topológico para determinar orden de ejecución
	executionOrder, err := o.topologicalSort()
	if err != nil {
		return nil, fmt.Errorf("failed to create execution order: %w", err)
	}

	// Semáforo para controlar concurrencia
	semaphore := make(chan struct{}, o.graph.concurrency)

	// WaitGroup para esperar que todos los nodos terminen
	var wg sync.WaitGroup

	// Canal para recopilar errores
	errorChan := make(chan error, len(executionOrder))

	// Mapa para trackear nodos completados
	completed := make(map[string]bool)
	completedMu := sync.RWMutex{}

	// Función para verificar si las dependencias están completadas
	dependenciesReady := func(nodeID string) bool {
		completedMu.RLock()
		defer completedMu.RUnlock()

		node := o.graph.nodes[nodeID]
		for _, dep := range node.Dependencies() {
			if !completed[dep] {
				return false
			}
		}
		return true
	}

	// Ejecutar nodos según el orden topológico y dependencias
	for _, nodeID := range executionOrder {
		node := o.graph.nodes[nodeID]

		wg.Add(1)
		go func(n Node) {
			defer wg.Done()

			// Esperar a que las dependencias estén listas
			for !dependenciesReady(n.ID()) {
				select {
				case <-ctx.Done():
					return
				case <-time.After(10 * time.Millisecond): // Polling cada 10ms
				}
			}

			// Verificar si el nodo puede ejecutarse
			if !n.CanExecute(state) {
				completedMu.Lock()
				completed[n.ID()] = true
				completedMu.Unlock()
				return
			}

			// Adquirir semáforo para controlar concurrencia
			select {
			case semaphore <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-semaphore }()

			// Ejecutar el nodo
			if statusNode, ok := n.(StatusNode); ok {
				statusNode.SetStatus(NodeRunning)
			}

			state.Events <- Event{
				Type:      "node_started",
				NodeID:    n.ID(),
				Timestamp: time.Now(),
			}

			err := n.Execute(ctx, state)

			completedMu.Lock()
			if err != nil {
				if statusNode, ok := n.(StatusNode); ok {
					statusNode.SetStatus(NodeFailed)
				}
				errorChan <- fmt.Errorf("node %s failed: %w", n.ID(), err)
				result.FailedNodes = append(result.FailedNodes, n.ID())
			} else {
				if statusNode, ok := n.(StatusNode); ok {
					statusNode.SetStatus(NodeCompleted)
				}
				result.ExecutedNodes = append(result.ExecutedNodes, n.ID())
			}
			completed[n.ID()] = true
			completedMu.Unlock()

			state.Events <- Event{
				Type:      "node_completed",
				NodeID:    n.ID(),
				Data:      map[string]interface{}{"success": err == nil},
				Timestamp: time.Now(),
			}
		}(node)
	}

	// Esperar que todos los nodos terminen
	wg.Wait()
	close(errorChan)

	// Recopilar errores
	var errors []error
	for err := range errorChan {
		errors = append(errors, err)
		result.Success = false
	}

	// Recopilar eventos finales
	close(state.Events)
	for event := range state.Events {
		result.Events = append(result.Events, event)
	}

	result.ExecutionTime = time.Since(startTime)
	result.FinalState = make(map[string]interface{})
	state.mu.RLock()
	for k, v := range state.Data {
		result.FinalState[k] = v
	}
	state.mu.RUnlock()

	if len(errors) > 0 {
		return result, fmt.Errorf("execution failed with %d errors", len(errors))
	}

	return result, nil
}

// topologicalSort realiza ordenamiento topológico del grafo
func (o *Orchestrator) topologicalSort() ([]string, error) {
	o.graph.mu.RLock()
	defer o.graph.mu.RUnlock()

	// Calcular grado de entrada para cada nodo
	inDegree := make(map[string]int)
	for nodeID := range o.graph.nodes {
		inDegree[nodeID] = 0
	}

	for _, neighbors := range o.graph.edges {
		for _, neighbor := range neighbors {
			inDegree[neighbor]++
		}
	}

	// Cola de nodos sin dependencias
	queue := make([]string, 0)
	for nodeID, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, nodeID)
		}
	}

	var result []string
	for len(queue) > 0 {
		// Tomar el primer nodo de la cola
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)

		// Reducir grado de entrada de vecinos
		for _, neighbor := range o.graph.edges[current] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	// Verificar si hay ciclos
	if len(result) != len(o.graph.nodes) {
		return nil, fmt.Errorf("graph contains cycles")
	}

	return result, nil
}