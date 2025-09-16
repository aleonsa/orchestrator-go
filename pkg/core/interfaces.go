package core

import (
	"context"
)

// Node define la interfaz que deben implementar todos los nodos
type Node interface {
	ID() string
	Execute(ctx context.Context, state *State) error
	Dependencies() []string // IDs de nodos que deben ejecutarse antes
	CanExecute(state *State) bool // Condiciones para poder ejecutar
}

// StatusNode interfaz para nodos que manejan status
type StatusNode interface {
	GetStatus() NodeStatus
	SetStatus(status NodeStatus)
}

// GraphBuilder interfaz para construir grafos
type GraphBuilder interface {
	AddNode(node Node) error
	AddEdge(from, to string) error
	Build() (*Graph, error)
}

// StateManager interfaz para manejo de estado
type StateManager interface {
	Get(key string) (interface{}, bool)
	Set(key string, value interface{})
	Update(updates map[string]interface{})
}

// EventEmitter interfaz para emisión de eventos
type EventEmitter interface {
	Emit(event Event)
	Subscribe(eventType string) <-chan Event
}