package core

// NewState crea un nuevo estado
func NewState() *State {
	return &State{
		Data:   make(map[string]interface{}),
		Events: make(chan Event, 100), // Buffer para eventos
	}
}

// Get obtiene un valor del estado de forma segura
func (s *State) Get(key string) (interface{}, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, exists := s.Data[key]
	return val, exists
}

// Set establece un valor en el estado de forma segura
func (s *State) Set(key string, value interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Data[key] = value
}

// Update actualiza múltiples valores atómicamente
func (s *State) Update(updates map[string]interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range updates {
		s.Data[k] = v
	}
}