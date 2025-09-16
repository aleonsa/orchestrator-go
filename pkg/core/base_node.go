package core

// NewBaseNode crea un nuevo nodo base
func NewBaseNode(id string, dependencies []string) BaseNode {
	return BaseNode{
		id:           id,
		dependencies: dependencies,
		status:       NodePending,
	}
}

// ID retorna el ID del nodo
func (n *BaseNode) ID() string {
	return n.id
}

// Dependencies retorna las dependencias del nodo
func (n *BaseNode) Dependencies() []string {
	return n.dependencies
}

// GetStatus retorna el estado actual del nodo
func (n *BaseNode) GetStatus() NodeStatus {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.status
}

// SetStatus establece el estado del nodo
func (n *BaseNode) SetStatus(status NodeStatus) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.status = status
}

// CanExecute implementación por defecto - siempre puede ejecutar
func (n *BaseNode) CanExecute(state *State) bool {
	return true
}