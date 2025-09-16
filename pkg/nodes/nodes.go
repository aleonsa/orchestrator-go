package nodes

import (
	"context"
	"fmt"
	"time"

	"orchestrator-go/pkg/agents"
	"orchestrator-go/pkg/core"
)

// ClassifierNode nodo que clasifica queries usando nuestro clasificador existente
type ClassifierNode struct {
	core.BaseNode
	classifier *agents.AIClassifier
}

// NewClassifierNode crea un nuevo nodo clasificador
func NewClassifierNode(id string, apiKey string) *ClassifierNode {
	var classifier *agents.AIClassifier
	if apiKey != "" {
		classifier = agents.NewAIClassifier(apiKey)
	}

	return &ClassifierNode{
		BaseNode:   core.NewBaseNode(id, []string{}),
		classifier: classifier,
	}
}

// Execute ejecuta la clasificación de la query
func (n *ClassifierNode) Execute(ctx context.Context, state *core.State) error {
	query, exists := state.Get("query")
	if !exists {
		return fmt.Errorf("no query found in state")
	}

	queryStr, ok := query.(string)
	if !ok {
		return fmt.Errorf("query is not a string")
	}

	// Simular tiempo de procesamiento
	select {
	case <-time.After(100 * time.Millisecond):
	case <-ctx.Done():
		return ctx.Err()
	}

	var classification agents.QueryType
	if n.classifier != nil {
		classification = n.classifier.ClassifyQuerySmart(queryStr)
	} else {
		classification = agents.ClassifyQuery(queryStr)
	}

	state.Set("classification", string(classification))
	state.Set("classified_by", n.ID())

	return nil
}

// CanExecute verifica si hay una query para clasificar
func (n *ClassifierNode) CanExecute(state *core.State) bool {
	_, exists := state.Get("query")
	return exists
}

// ResponseGeneratorNode genera respuestas basadas en la clasificación
type ResponseGeneratorNode struct {
	core.BaseNode
	responses map[agents.QueryType][]string
}

// NewResponseGeneratorNode crea un nuevo generador de respuestas
func NewResponseGeneratorNode(id string, dependencies []string) *ResponseGeneratorNode {
	responses := map[agents.QueryType][]string{
		agents.FAQ: {
			"Consulta nuestras FAQ en el sitio web",
			"Para horarios: Lunes a Viernes 9-18h",
			"Para devoluciones: Tienes 30 días desde la compra",
		},
		agents.Payment: {
			"Revisando el estado de tu transacción...",
			"Contactando con el departamento de pagos",
			"Tu pago está siendo procesado",
		},
		agents.Escalate: {
			"Transfiriendo a un agente humano...",
			"Un especialista te atenderá pronto",
			"Escalando tu consulta al supervisor",
		},
	}

	return &ResponseGeneratorNode{
		BaseNode: core.NewBaseNode(id, dependencies),
		responses: responses,
	}
}

// Execute genera la respuesta apropiada
func (n *ResponseGeneratorNode) Execute(ctx context.Context, state *core.State) error {
	classificationValue, exists := state.Get("classification")
	if !exists {
		return fmt.Errorf("no classification found in state")
	}

	classificationStr, ok := classificationValue.(string)
	if !ok {
		return fmt.Errorf("classification is not a string")
	}

	classification := agents.QueryType(classificationStr)

	// Simular tiempo de generación
	select {
	case <-time.After(50 * time.Millisecond):
	case <-ctx.Done():
		return ctx.Err()
	}

	responses, exists := n.responses[classification]
	if !exists || len(responses) == 0 {
		return fmt.Errorf("no responses available for classification: %s", classification)
	}

	// Seleccionar la primera respuesta (podrías hacer esto más inteligente)
	response := responses[0]
	state.Set("response", response)
	state.Set("response_generated_by", n.ID())

	return nil
}

// CanExecute verifica si hay una clasificación disponible
func (n *ResponseGeneratorNode) CanExecute(state *core.State) bool {
	_, exists := state.Get("classification")
	return exists
}

// LoggerNode registra eventos y estados
type LoggerNode struct {
	core.BaseNode
	logLevel string
}

// NewLoggerNode crea un nuevo nodo de logging
func NewLoggerNode(id string, dependencies []string, logLevel string) *LoggerNode {
	return &LoggerNode{
		BaseNode: core.NewBaseNode(id, dependencies),
		logLevel: logLevel,
	}
}

// Execute registra el estado actual
func (n *LoggerNode) Execute(ctx context.Context, state *core.State) error {
	timestamp := time.Now().Format(time.RFC3339)

	// Log de información básica (no podemos acceder a todos los datos directamente)
	fmt.Printf("[%s] Logger %s - Estado registrado\n", timestamp, n.ID())

	// Agregar información de logging al estado
	state.Set("last_logged_at", timestamp)
	state.Set("logged_by", n.ID())

	return nil
}

// ConditionalNode ejecuta solo si se cumple una condición
type ConditionalNode struct {
	core.BaseNode
	condition func(*core.State) bool
	action    func(context.Context, *core.State) error
}

// NewConditionalNode crea un nodo condicional
func NewConditionalNode(id string, dependencies []string, condition func(*core.State) bool, action func(context.Context, *core.State) error) *ConditionalNode {
	return &ConditionalNode{
		BaseNode:  core.NewBaseNode(id, dependencies),
		condition: condition,
		action:    action,
	}
}

// Execute ejecuta la acción si se cumple la condición
func (n *ConditionalNode) Execute(ctx context.Context, state *core.State) error {
	if !n.condition(state) {
		state.Set(fmt.Sprintf("%s_skipped", n.ID()), true)
		return nil
	}

	return n.action(ctx, state)
}

// CanExecute verifica la condición
func (n *ConditionalNode) CanExecute(state *core.State) bool {
	return n.condition(state)
}

// ParallelNode ejecuta múltiples acciones en paralelo
type ParallelNode struct {
	core.BaseNode
	actions []func(context.Context, *core.State) error
}

// NewParallelNode crea un nodo que ejecuta acciones en paralelo
func NewParallelNode(id string, dependencies []string, actions []func(context.Context, *core.State) error) *ParallelNode {
	return &ParallelNode{
		BaseNode: core.NewBaseNode(id, dependencies),
		actions:  actions,
	}
}

// Execute ejecuta todas las acciones en paralelo
func (n *ParallelNode) Execute(ctx context.Context, state *core.State) error {
	if len(n.actions) == 0 {
		return nil
	}

	// Canal para recopilar errores
	errorChan := make(chan error, len(n.actions))

	// Ejecutar todas las acciones en paralelo
	for i, action := range n.actions {
		go func(idx int, act func(context.Context, *core.State) error) {
			if err := act(ctx, state); err != nil {
				errorChan <- fmt.Errorf("action %d failed: %w", idx, err)
			} else {
				errorChan <- nil
			}
		}(i, action)
	}

	// Recopilar resultados
	var errors []error
	for i := 0; i < len(n.actions); i++ {
		if err := <-errorChan; err != nil {
			errors = append(errors, err)
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("parallel execution failed with %d errors: %v", len(errors), errors)
	}

	state.Set(fmt.Sprintf("%s_parallel_completed", n.ID()), len(n.actions))
	return nil
}

// DelayNode introduce una pausa en la ejecución
type DelayNode struct {
	core.BaseNode
	delay time.Duration
}

// NewDelayNode crea un nodo que introduce una pausa
func NewDelayNode(id string, dependencies []string, delay time.Duration) *DelayNode {
	return &DelayNode{
		BaseNode: core.NewBaseNode(id, dependencies),
		delay:    delay,
	}
}

// Execute introduce la pausa especificada
func (n *DelayNode) Execute(ctx context.Context, state *core.State) error {
	select {
	case <-time.After(n.delay):
		state.Set(fmt.Sprintf("%s_delay_completed", n.ID()), n.delay.String())
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}