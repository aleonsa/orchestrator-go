package main

import (
	"context"
	"testing"
	"time"
)

func TestState_ConcurrentAccess(t *testing.T) {
	state := NewState()

	// Test de escritura concurrente
	done := make(chan bool)

	// Goroutine que escribe
	go func() {
		for i := 0; i < 100; i++ {
			state.Set("key", i)
		}
		done <- true
	}()

	// Goroutine que lee
	go func() {
		for i := 0; i < 100; i++ {
			state.Get("key")
		}
		done <- true
	}()

	// Esperar que ambas terminen
	<-done
	<-done

	// Verificar que el estado final es consistente
	if val, exists := state.Get("key"); !exists {
		t.Error("Expected key to exist after concurrent access")
	} else if val == nil {
		t.Error("Expected non-nil value after concurrent access")
	}
}

func TestGraph_AddNode(t *testing.T) {
	graph := NewGraph(2)

	node := NewClassifierNode("test_classifier", "")

	err := graph.AddNode(node)
	if err != nil {
		t.Errorf("Expected no error adding node, got: %v", err)
	}

	// Intentar añadir el mismo nodo otra vez
	err = graph.AddNode(node)
	if err == nil {
		t.Error("Expected error when adding duplicate node")
	}
}

func TestGraph_AddEdge(t *testing.T) {
	graph := NewGraph(2)

	node1 := NewClassifierNode("node1", "")
	node2 := NewResponseGeneratorNode("node2", []string{"node1"})

	graph.AddNode(node1)
	graph.AddNode(node2)

	err := graph.AddEdge("node1", "node2")
	if err != nil {
		t.Errorf("Expected no error adding edge, got: %v", err)
	}

	// Intentar añadir arista a nodo inexistente
	err = graph.AddEdge("node1", "nonexistent")
	if err == nil {
		t.Error("Expected error when adding edge to nonexistent node")
	}
}

func TestOrchestrator_TopologicalSort(t *testing.T) {
	graph := NewGraph(2)
	orchestrator := NewOrchestrator(graph)

	// Crear una cadena simple: A -> B -> C
	nodeA := NewClassifierNode("A", "")
	nodeB := NewResponseGeneratorNode("B", []string{"A"})
	nodeC := NewLoggerNode("C", []string{"B"}, "INFO")

	graph.AddNode(nodeA)
	graph.AddNode(nodeB)
	graph.AddNode(nodeC)
	graph.AddEdge("A", "B")
	graph.AddEdge("B", "C")

	order, err := orchestrator.topologicalSort()
	if err != nil {
		t.Errorf("Expected no error in topological sort, got: %v", err)
	}

	if len(order) != 3 {
		t.Errorf("Expected 3 nodes in order, got %d", len(order))
	}

	// Verificar que A viene antes que B, y B antes que C
	aIndex, bIndex, cIndex := -1, -1, -1
	for i, nodeID := range order {
		switch nodeID {
		case "A":
			aIndex = i
		case "B":
			bIndex = i
		case "C":
			cIndex = i
		}
	}

	if aIndex >= bIndex || bIndex >= cIndex {
		t.Errorf("Incorrect topological order: %v", order)
	}
}

func TestOrchestrator_Execute(t *testing.T) {
	graph := NewGraph(2)
	orchestrator := NewOrchestrator(graph)

	// Pipeline simple: classifier -> response_generator
	classifier := NewClassifierNode("classifier", "")
	responseGen := NewResponseGeneratorNode("response_generator", []string{"classifier"})

	graph.AddNode(classifier)
	graph.AddNode(responseGen)
	graph.AddEdge("classifier", "response_generator")

	state := NewState()
	state.Set("query", "¿Cuáles son sus horarios?")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := orchestrator.Execute(ctx, state)

	if err != nil {
		t.Errorf("Expected no error in execution, got: %v", err)
	}

	if !result.Success {
		t.Error("Expected successful execution")
	}

	if len(result.ExecutedNodes) != 2 {
		t.Errorf("Expected 2 executed nodes, got %d", len(result.ExecutedNodes))
	}

	// Verificar que el estado contiene los resultados esperados
	if _, exists := state.Get("classification"); !exists {
		t.Error("Expected classification in state")
	}

	if _, exists := state.Get("response"); !exists {
		t.Error("Expected response in state")
	}
}

func TestOrchestrator_ConcurrentExecution(t *testing.T) {
	graph := NewGraph(3) // Permitir alta concurrencia
	orchestrator := NewOrchestrator(graph)

	// Crear nodos que pueden ejecutarse en paralelo
	delay1 := NewDelayNode("delay1", []string{}, 100*time.Millisecond)
	delay2 := NewDelayNode("delay2", []string{}, 150*time.Millisecond)
	delay3 := NewDelayNode("delay3", []string{}, 120*time.Millisecond)

	// Nodo final que depende de todos
	final := NewLoggerNode("final", []string{"delay1", "delay2", "delay3"}, "INFO")

	graph.AddNode(delay1)
	graph.AddNode(delay2)
	graph.AddNode(delay3)
	graph.AddNode(final)

	state := NewState()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	start := time.Now()
	result, err := orchestrator.Execute(ctx, state)
	duration := time.Since(start)

	if err != nil {
		t.Errorf("Expected no error in concurrent execution, got: %v", err)
	}

	if !result.Success {
		t.Error("Expected successful concurrent execution")
	}

	// La ejecución debería tomar menos tiempo que la suma de todos los delays
	// (150ms del más lento + overhead) vs (370ms si fuera secuencial)
	if duration > 300*time.Millisecond {
		t.Errorf("Execution took too long: %v, expected around 150ms", duration)
	}
}

func TestOrchestrator_ContextCancellation(t *testing.T) {
	graph := NewGraph(1)
	orchestrator := NewOrchestrator(graph)

	// Nodo que toma mucho tiempo
	longRunning := NewDelayNode("long_running", []string{}, 5*time.Second)
	graph.AddNode(longRunning)

	state := NewState()

	// Contexto que se cancela rápidamente
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()
	result, err := orchestrator.Execute(ctx, state)
	duration := time.Since(start)

	// Debería fallar debido a timeout
	if err == nil {
		t.Error("Expected error due to context cancellation")
	}

	// Debería terminar rápidamente, no esperar los 5 segundos completos
	if duration > 200*time.Millisecond {
		t.Errorf("Execution took too long after cancellation: %v", duration)
	}

	if result == nil {
		t.Error("Expected result even on failure")
	}
}

func TestConditionalNode_Execution(t *testing.T) {
	state := NewState()
	state.Set("should_execute", true)

	executed := false

	node := NewConditionalNode(
		"conditional",
		[]string{},
		func(s *State) bool {
			val, exists := s.Get("should_execute")
			return exists && val.(bool)
		},
		func(ctx context.Context, s *State) error {
			executed = true
			s.Set("conditional_executed", true)
			return nil
		},
	)

	ctx := context.Background()
	err := node.Execute(ctx, state)

	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	if !executed {
		t.Error("Expected conditional action to be executed")
	}

	if val, exists := state.Get("conditional_executed"); !exists || !val.(bool) {
		t.Error("Expected conditional_executed to be true in state")
	}
}

func TestParallelNode_Execution(t *testing.T) {
	state := NewState()

	action1Executed := false
	action2Executed := false

	actions := []func(context.Context, *State) error{
		func(ctx context.Context, s *State) error {
			time.Sleep(50 * time.Millisecond)
			action1Executed = true
			s.Set("action1", true)
			return nil
		},
		func(ctx context.Context, s *State) error {
			time.Sleep(30 * time.Millisecond)
			action2Executed = true
			s.Set("action2", true)
			return nil
		},
	}

	node := NewParallelNode("parallel", []string{}, actions)

	ctx := context.Background()
	start := time.Now()
	err := node.Execute(ctx, state)
	duration := time.Since(start)

	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}

	if !action1Executed || !action2Executed {
		t.Error("Expected both actions to be executed")
	}

	// Debería tomar aproximadamente 50ms (el más lento), no 80ms (suma)
	if duration > 70*time.Millisecond {
		t.Errorf("Parallel execution took too long: %v", duration)
	}

	// Verificar que ambas acciones establecieron valores en el estado
	if val, exists := state.Get("action1"); !exists || !val.(bool) {
		t.Error("Expected action1 to be true in state")
	}

	if val, exists := state.Get("action2"); !exists || !val.(bool) {
		t.Error("Expected action2 to be true in state")
	}
}