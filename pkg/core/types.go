package core

import (
	"sync"
	"time"
)

// NodeStatus representa el estado de un nodo
type NodeStatus string

const (
	NodePending   NodeStatus = "pending"
	NodeRunning   NodeStatus = "running"
	NodeCompleted NodeStatus = "completed"
	NodeFailed    NodeStatus = "failed"
	NodeSkipped   NodeStatus = "skipped"
)

// Event representa un evento en el sistema
type Event struct {
	Type      string                 `json:"type"`
	NodeID    string                 `json:"node_id"`
	Data      map[string]interface{} `json:"data"`
	Timestamp time.Time              `json:"timestamp"`
}

// ExecutionResult contiene el resultado de la ejecución del grafo
type ExecutionResult struct {
	Success        bool                    `json:"success"`
	ExecutedNodes  []string                `json:"executed_nodes"`
	FailedNodes    []string                `json:"failed_nodes"`
	ExecutionTime  time.Duration           `json:"execution_time"`
	FinalState     map[string]interface{}  `json:"final_state"`
	Events         []Event                 `json:"events"`
}

// State representa el estado compartido entre nodos
type State struct {
	Data   map[string]interface{} // Datos del estado
	mu     sync.RWMutex          // Mutex para acceso concurrente seguro
	Events chan Event            // Canal para eventos del sistema
}

// Graph representa el grafo de ejecución
type Graph struct {
	nodes       map[string]Node
	edges       map[string][]string // adjacency list
	mu          sync.RWMutex
	concurrency int // máximo número de nodos ejecutándose concurrentemente
}

// Orchestrator es el motor principal que ejecuta el grafo
type Orchestrator struct {
	graph *Graph
}

// BaseNode proporciona funcionalidad común para todos los nodos
type BaseNode struct {
	id           string
	dependencies []string
	status       NodeStatus
	mu           sync.RWMutex
}