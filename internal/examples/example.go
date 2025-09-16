package examples

import (
	"context"
	"fmt"
	"time"

	"orchestrator-go/internal/config"
	"orchestrator-go/pkg/agents"
	"orchestrator-go/pkg/core"
	"orchestrator-go/pkg/nodes"
)

// RunOrchestatorExample demuestra cómo usar el orquestrador
func RunOrchestatorExample(cfg *config.Config) {
	fmt.Println("=== Ejemplo del Orquestador de Estados ===\n")

	// Crear un grafo con concurrencia de la configuración
	graph := core.NewGraph(cfg.OrchestratorConcurrency)

	// Crear nodos del pipeline (usar API key de configuración si está disponible)
	classifier := nodes.NewClassifierNode("classifier", cfg.OpenAIAPIKey)
	responseGen := nodes.NewResponseGeneratorNode("response_generator", []string{"classifier"})
	logger1 := nodes.NewLoggerNode("logger_start", []string{}, "INFO")
	logger2 := nodes.NewLoggerNode("logger_end", []string{"response_generator"}, "INFO")

	// Nodo condicional que solo ejecuta para queries de pago
	paymentProcessor := nodes.NewConditionalNode(
		"payment_processor",
		[]string{"classifier"},
		func(state *core.State) bool {
			if classification, exists := state.Get("classification"); exists {
				return classification == string(agents.Payment)
			}
			return false
		},
		func(ctx context.Context, state *core.State) error {
			fmt.Println("  🏦 Procesando consulta de pago...")
			time.Sleep(200 * time.Millisecond) // Simular procesamiento
			state.Set("payment_processed", true)
			return nil
		},
	)

	// Nodo paralelo para tareas de análisis
	analyzer := nodes.NewParallelNode(
		"analyzer",
		[]string{"classifier"},
		[]func(context.Context, *core.State) error{
			func(ctx context.Context, state *core.State) error {
				fmt.Println("  📊 Analizando sentimiento...")
				time.Sleep(100 * time.Millisecond)
				state.Set("sentiment", "neutral")
				return nil
			},
			func(ctx context.Context, state *core.State) error {
				fmt.Println("  🔍 Analizando complejidad...")
				time.Sleep(150 * time.Millisecond)
				state.Set("complexity", "medium")
				return nil
			},
			func(ctx context.Context, state *core.State) error {
				fmt.Println("  🌐 Detectando idioma...")
				time.Sleep(80 * time.Millisecond)
				state.Set("language", "es")
				return nil
			},
		},
	)

	// Añadir nodos al grafo
	nodeList := []core.Node{classifier, responseGen, logger1, logger2, paymentProcessor, analyzer}
	for _, node := range nodeList {
		if err := graph.AddNode(node); err != nil {
			fmt.Printf("Error añadiendo nodo: %v\n", err)
			return
		}
	}

	// Crear orquestrador
	orchestrator := core.NewOrchestrator(graph)

	// Casos de prueba
	testCases := []struct {
		name  string
		query string
	}{
		{"Consulta FAQ", "¿Cuáles son sus horarios de atención?"},
		{"Consulta de Pago", "Estado de la transacción TXN001"},
		{"Consulta Compleja", "Quiero cancelar mi suscripción premium"},
	}

	for i, testCase := range testCases {
		fmt.Printf("--- Caso %d: %s ---\n", i+1, testCase.name)

		// Crear estado inicial
		state := core.NewState()
		state.Set("query", testCase.query)
		state.Set("user_id", fmt.Sprintf("user_%d", i+1))
		state.Set("timestamp", time.Now().Unix())

		// Crear contexto con timeout
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// Ejecutar el grafo
		fmt.Printf("Query: %s\n", testCase.query)
		result, err := orchestrator.Execute(ctx, state)

		if err != nil {
			fmt.Printf("❌ Error en la ejecución: %v\n", err)
		} else {
			fmt.Printf("✅ Ejecución completada en %v\n", result.ExecutionTime)
		}

		// Mostrar resultados
		if result != nil {
			fmt.Printf("Nodos ejecutados: %v\n", result.ExecutedNodes)
			if len(result.FailedNodes) > 0 {
				fmt.Printf("Nodos fallidos: %v\n", result.FailedNodes)
			}

			// Mostrar estado final relevante
			if response, exists := state.Get("response"); exists {
				fmt.Printf("Respuesta: %s\n", response)
			}
			if classification, exists := state.Get("classification"); exists {
				fmt.Printf("Clasificación: %s\n", classification)
			}
			if sentiment, exists := state.Get("sentiment"); exists {
				fmt.Printf("Sentimiento: %s\n", sentiment)
			}
			if paymentProcessed, exists := state.Get("payment_processed"); exists && paymentProcessed.(bool) {
				fmt.Printf("💳 Pago procesado\n")
			}
		}

		fmt.Println()
	}
}

// DemoConcurrency demuestra la ejecución concurrente
func DemoConcurrency(cfg *config.Config) {
	fmt.Println("=== Demo de Concurrencia ===\n")

	graph := core.NewGraph(cfg.OrchestratorConcurrency + 2) // Concurrencia alta para este demo

	// Crear múltiples nodos que pueden ejecutarse en paralelo
	for i := 1; i <= 6; i++ {
		nodeID := fmt.Sprintf("worker_%d", i)
		delay := time.Duration(i*100) * time.Millisecond

		worker := nodes.NewDelayNode(nodeID, []string{}, delay)
		graph.AddNode(worker)
	}

	// Nodo final que depende de todos los workers
	finalNode := nodes.NewLoggerNode("final", []string{"worker_1", "worker_2", "worker_3", "worker_4", "worker_5", "worker_6"}, "INFO")
	graph.AddNode(finalNode)

	orchestrator := core.NewOrchestrator(graph)
	state := core.NewState()
	state.Set("demo", "concurrency")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	fmt.Println("Ejecutando 6 workers en paralelo...")
	start := time.Now()

	result, err := orchestrator.Execute(ctx, state)

	fmt.Printf("Tiempo total: %v\n", time.Since(start))

	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Nodos ejecutados: %v\n", result.ExecutedNodes)
		fmt.Printf("Tiempo de ejecución reportado: %v\n", result.ExecutionTime)
	}
}

// DemoEventHandling demuestra el manejo de eventos
func DemoEventHandling(cfg *config.Config) {
	fmt.Println("=== Demo de Manejo de Eventos ===\n")

	graph := core.NewGraph(cfg.OrchestratorConcurrency)

	// Crear pipeline simple
	classifier := nodes.NewClassifierNode("classifier", "")
	responseGen := nodes.NewResponseGeneratorNode("response_generator", []string{"classifier"})

	graph.AddNode(classifier)
	graph.AddNode(responseGen)

	orchestrator := core.NewOrchestrator(graph)
	state := core.NewState()
	state.Set("query", "¿Cuánto cuesta el envío?")

	// Goroutine para manejar eventos en tiempo real
	go func() {
		for event := range state.Events {
			switch event.Type {
			case "node_started":
				fmt.Printf("🚀 Nodo %s iniciado a las %s\n", event.NodeID, event.Timestamp.Format("15:04:05.000"))
			case "node_completed":
				success := event.Data["success"].(bool)
				status := "✅"
				if !success {
					status = "❌"
				}
				fmt.Printf("%s Nodo %s completado a las %s\n", status, event.NodeID, event.Timestamp.Format("15:04:05.000"))
			}
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := orchestrator.Execute(ctx, state)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("\nResumen de eventos: %d eventos capturados\n", len(result.Events))
	}
}