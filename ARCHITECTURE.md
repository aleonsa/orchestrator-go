# 📖 Arquitectura del Orquestador Go

Este documento explica la estructura y funcionamiento del orquestador, especialmente para desarrolladores que no están familiarizados con Go.

## 🏗️ Estructura General del Proyecto

```
orchestrator-go/
├── cmd/orchestrator/         # 🚀 Aplicación principal
│   └── main.go              # Punto de entrada del programa
├── pkg/                     # 📦 Packages públicos (reutilizables)
│   ├── core/               # ⚡ Núcleo del orquestrador
│   ├── nodes/              # 🔧 Tipos de nodos específicos
│   └── agents/             # 🤖 Agentes (clasificadores, etc.)
├── internal/               # 🔒 Código interno (no exportable)
│   └── examples/           # 📋 Ejemplos de uso
├── test/                   # 🧪 Tests organizados
├── docs/                   # 📚 Documentación
├── scripts/                # 🛠️ Scripts de desarrollo
└── *.md, go.mod           # Archivos de configuración
```

---

## 📁 Explicación Detallada por Directorio

### 🚀 `cmd/orchestrator/` - Aplicación Principal

#### `main.go`
**Propósito**: Punto de entrada del programa. Aquí es donde comienza la ejecución.

**Qué hace**:
1. **Demuestra el clasificador básico**: Toma queries en español y las clasifica en FAQ, Payment, o Escalate
2. **Ejecuta ejemplos del orquestrador**: Llama a las funciones de demostración que muestran workflows completos
3. **Importa otros modules**: Usa código de `pkg/agents` e `internal/examples`

**Conceptos importantes**:
- `import`: Trae código de otros archivos/packages
- `func main()`: La función especial donde comienza todo programa Go
- **Packages**: Go organiza código en packages (similar a módulos en Python)

---

### 📦 `pkg/` - Packages Públicos (Reutilizables)

En Go, todo código en `pkg/` puede ser importado por otros proyectos. Es la parte "pública" de tu biblioteca.

#### ⚡ `pkg/core/` - Núcleo del Orquestador

**`types.go`** - Definiciones de Tipos Básicos
```go
type NodeStatus string  // Define estados como "pending", "running", "completed"
type Event struct { ... }  // Eventos del sistema con timestamps
type State struct { ... }  // Estado compartido entre nodos
```

**`interfaces.go`** - Contratos/Interfaces
```go
type Node interface {
    ID() string
    Execute(ctx context.Context, state *State) error
    Dependencies() []string
    CanExecute(state *State) bool
}
```
- **Interface**: Un "contrato" que define qué métodos debe tener un tipo
- Cualquier tipo que implemente estos métodos es un `Node`
- **Polimorfismo**: Diferentes tipos de nodos (Classifier, Logger, etc.) pueden ser tratados igual

**`state.go`** - Manejo de Estado Thread-Safe
```go
func (s *State) Get(key string) (interface{}, bool)
func (s *State) Set(key string, value interface{})
```
- **Thread-safe**: Múltiples goroutines pueden acceder al estado simultáneamente sin corromper datos
- **Mutex (sync.RWMutex)**: Bloqueo que permite múltiples lectores O un escritor (nunca ambos)
- **Atomic operations**: Las operaciones Get/Set son atómicas (indivisibles)

**`graph.go`** - Manejo de Grafos
```go
func (g *Graph) AddNode(node Node) error
func (g *Graph) AddEdge(from, to string) error
```
- **Grafo dirigido**: Nodos conectados con flechas que indican orden de ejecución
- **Adjacency list**: Estructura de datos que guarda qué nodos están conectados
- **Validation**: Verifica que nodos existan antes de crear conexiones

**`base_node.go`** - Implementación Base para Nodos
```go
func (n *BaseNode) SetStatus(status NodeStatus)
func (n *BaseNode) GetStatus() NodeStatus
```
- **Embedding**: Otros nodos "embeben" BaseNode para heredar funcionalidad común
- **Thread-safe status**: El estado del nodo se protege con mutex

**`orchestrator.go`** - Motor de Ejecución Principal

**🔥 CONCEPTOS AVANZADOS DE CONCURRENCIA:**

```go
func (o *Orchestrator) Execute(ctx context.Context, state *State) (*ExecutionResult, error) {
    // 1. ORDENAMIENTO TOPOLÓGICO
    executionOrder, err := o.topologicalSort()

    // 2. CONTROL DE CONCURRENCIA
    semaphore := make(chan struct{}, o.graph.concurrency)

    // 3. SINCRONIZACIÓN
    var wg sync.WaitGroup

    // 4. EJECUCIÓN PARALELA
    for _, nodeID := range executionOrder {
        wg.Add(1)
        go func(n Node) {
            defer wg.Done()

            // 5. CONTROL DE SEMÁFORO
            semaphore <- struct{}{}        // Adquirir
            defer func() { <-semaphore }() // Liberar

            // 6. EJECUCIÓN DEL NODO
            err := n.Execute(ctx, state)
        }(node)
    }

    wg.Wait() // Esperar que todos terminen
}
```

**Explicación de Concurrencia**:

1. **Goroutines**: Hilos ligeros que Go maneja eficientemente
   - `go func(){}()`: Ejecuta la función en una goroutine separada
   - Miles de goroutines pueden ejecutarse con poco overhead

2. **Channels**: Tubos para comunicación entre goroutines
   - `semaphore := make(chan struct{}, 3)`: Canal buffered que limita a 3 ejecuciones simultáneas
   - `semaphore <- struct{}{}`: Envía valor (bloquea si está lleno)
   - `<-semaphore`: Recibe valor (libera espacio)

3. **WaitGroup**: Contador para esperar que goroutines terminen
   - `wg.Add(1)`: Incrementa contador
   - `wg.Done()`: Decrementa contador
   - `wg.Wait()`: Bloquea hasta que contador sea 0

4. **Context**: Sistema de cancelación y timeouts
   - `ctx.Done()`: Canal que se cierra cuando se cancela
   - Permite cancelar operaciones de forma limpia

5. **Ordenamiento Topológico**: Algoritmo que ordena nodos respetando dependencias
   - Si A depende de B, entonces B se ejecuta antes que A
   - Detecta ciclos (dependencias circulares)

---

#### 🔧 `pkg/nodes/` - Tipos de Nodos Específicos

**`nodes.go`** - Implementaciones de Nodos Especializados

**ClassifierNode**: Clasifica queries usando IA o reglas básicas
```go
type ClassifierNode struct {
    core.BaseNode                    // Hereda funcionalidad común
    classifier *agents.AIClassifier  // Clasificador de IA opcional
}
```

**ResponseGeneratorNode**: Genera respuestas basadas en clasificación
- Mapea tipos de consulta (FAQ, Payment, Escalate) a respuestas predefinidas
- Depende de ClassifierNode (solo ejecuta después de clasificar)

**ConditionalNode**: Ejecuta solo si se cumple una condición
```go
condition func(*core.State) bool        // Función que evalúa estado
action func(context.Context, *core.State) error  // Acción a ejecutar
```

**ParallelNode**: Ejecuta múltiples acciones simultáneamente
```go
// Lanza todas las acciones en goroutines separadas
for i, action := range n.actions {
    go func(idx int, act func(context.Context, *core.State) error) {
        // Ejecuta acción en paralelo
    }(i, action)
}
```

**DelayNode**: Introduce pausas controladas
- Útil para simular procesamiento o rate limiting
- Respeta cancelación del contexto

**LoggerNode**: Registra estado y eventos
- Thread-safe logging
- Timestamps precisos

---

#### 🤖 `pkg/agents/` - Agentes de Clasificación

**`types.go`** - Tipos para Clasificación
```go
type QueryType string
const (
    FAQ      QueryType = "faq"
    Payment  QueryType = "payment"
    Escalate QueryType = "escalate"
)
```

**`basic_classifier.go`** - Clasificación por Palabras Clave
- Busca palabras específicas en queries
- Algoritmo simple pero efectivo
- No requiere conexión externa

**`classifier.go`** - Clasificación con IA (OpenAI)
```go
type AIClassifier struct {
    client *openai.Client
}

func (c *AIClassifier) ClassifyQuerySmart(query string) QueryType {
    result, err := c.ClassifyQueryAI(ctx, query)
    if err != nil {
        // FALLBACK: Si falla IA, usa clasificador básico
        return ClassifyQuery(query)
    }
    return result
}
```
- **Fallback mechanism**: Si la IA falla, usa el clasificador básico
- **Resilient design**: El sistema nunca falla completamente

---

### 🔒 `internal/` - Código Interno

#### 📋 `internal/examples/` - Ejemplos de Uso

**`example.go`** - Demostraciones Completas

**RunOrchestatorExample()**: Workflow completo
```go
// 1. Crear grafo con concurrencia limitada
graph := core.NewGraph(3)

// 2. Crear nodos especializados
classifier := nodes.NewClassifierNode("classifier", "")
responseGen := nodes.NewResponseGeneratorNode("response_generator", []string{"classifier"})

// 3. Nodo condicional (solo para pagos)
paymentProcessor := nodes.NewConditionalNode(
    "payment_processor",
    []string{"classifier"},
    func(state *core.State) bool {
        classification, _ := state.Get("classification")
        return classification == string(agents.Payment)
    },
    func(ctx context.Context, state *core.State) error {
        // Procesar pago
        return nil
    },
)

// 4. Nodo paralelo (análisis simultáneo)
analyzer := nodes.NewParallelNode(
    "analyzer",
    []string{"classifier"},
    []func(context.Context, *core.State) error{
        // Análisis de sentimiento
        func(ctx context.Context, state *core.State) error { ... },
        // Análisis de complejidad
        func(ctx context.Context, state *core.State) error { ... },
        // Detección de idioma
        func(ctx context.Context, state *core.State) error { ... },
    },
)
```

**DemoConcurrency()**: Demuestra ejecución paralela
- 6 workers ejecutándose simultáneamente
- Tiempo total ≈ tiempo del worker más lento (no suma de todos)
- Demuestra eficiencia de la concurrencia

**DemoEventHandling()**: Manejo de eventos en tiempo real
```go
// Goroutine separada para manejar eventos
go func() {
    for event := range state.Events {
        switch event.Type {
        case "node_started":
            fmt.Printf("🚀 Nodo %s iniciado\n", event.NodeID)
        case "node_completed":
            fmt.Printf("✅ Nodo %s completado\n", event.NodeID)
        }
    }
}()
```

---

### 🧪 `test/` - Tests Organizados

**`orchestrator_test.go`** - Tests del Motor Principal
- Tests de concurrencia
- Tests de cancelación (context)
- Tests de ordenamiento topológico
- Tests de manejo de errores

**`main_test.go`** - Tests del Clasificador Básico
**`classifier_test.go`** - Tests del Clasificador de IA

---

### 🛠️ `scripts/` - Scripts de Desarrollo

**`run.sh`** - Script de Conveniencia
```bash
./scripts/run.sh demo  # Ejecuta demostraciones
./scripts/run.sh test  # Ejecuta todos los tests
```

---

## 🔧 Conceptos Técnicos Clave de Go

### 1. **Goroutines** (Concurrencia)
```go
go func() {
    // Esta función se ejecuta en paralelo
}()
```
- Hilos ligeros manejados por Go runtime
- Muy eficientes: puedes tener miles sin problema
- Comunicación via channels

### 2. **Channels** (Comunicación)
```go
ch := make(chan string, 10)  // Canal buffered
ch <- "mensaje"              // Enviar
msg := <-ch                  // Recibir
```

### 3. **Interfaces** (Polimorfismo)
```go
type Node interface {
    Execute() error
}
// Cualquier tipo con método Execute() es un Node
```

### 4. **Embedding** (Composición)
```go
type ClassifierNode struct {
    BaseNode  // "Hereda" métodos de BaseNode
    // campos adicionales
}
```

### 5. **Context** (Cancelación)
```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
// Se cancela automáticamente después de 5 segundos
```

### 6. **Mutex** (Thread Safety)
```go
var mu sync.RWMutex
mu.Lock()         // Bloquear para escritura
defer mu.Unlock() // Desbloquear al salir
```

---

## 🚀 Flujo de Ejecución Típico

1. **main.go** inicia el programa
2. **Crea un grafo** con nodos y dependencias
3. **Orquestador** analiza dependencias (ordenamiento topológico)
4. **Ejecuta nodos** en paralelo respetando dependencias
5. **Estado compartido** se actualiza de forma thread-safe
6. **Eventos** se emiten para monitoring
7. **Resultados** se recopilan y retornan

---

## 💡 Ventajas de esta Arquitectura

1. **Escalabilidad**: Fácil agregar nuevos tipos de nodos
2. **Performance**: Ejecución paralela real
3. **Robustez**: Thread-safe, manejo de errores
4. **Flexibilidad**: Configuración dinámica de workflows
5. **Observabilidad**: Sistema de eventos integrado
6. **Testabilidad**: Código modular y bien separado

---

## 🎯 Próximos Pasos para Expandir

1. **Nuevos Nodos**: Agregar en `pkg/nodes/`
2. **Nuevos Agentes**: Agregar en `pkg/agents/`
3. **Persistencia**: Agregar en `pkg/storage/`
4. **APIs**: Agregar en `cmd/api/`
5. **Monitoring**: Agregar en `pkg/monitoring/`

La arquitectura está diseñada para crecer sin romper el código existente.