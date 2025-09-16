# Orchestrator Go

Un sistema de orquestación de workflows inspirado en LangGraph, construido aprovechando las características de concurrencia de Go.

## 🏗️ Arquitectura

```
orchestrator-go/
├── cmd/orchestrator/     # Aplicación principal
├── pkg/                  # Packages públicos reutilizables
│   ├── core/            # Núcleo del orquestador (State, Graph, interfaces)
│   ├── nodes/           # Tipos de nodos (Classifier, Logger, etc.)
│   ├── agents/          # Agentes específicos (AI classifier, etc.)
│   └── utils/           # Utilidades compartidas
├── internal/            # Código interno
│   ├── config/         # Configuración
│   └── examples/       # Ejemplos de uso
├── test/               # Tests de integración
├── docs/               # Documentación
└── scripts/            # Scripts de desarrollo
```

## 🚀 Características

- **Concurrencia nativa**: Ejecuta nodos en paralelo usando goroutines
- **Estado thread-safe**: Manejo seguro de estado compartido con mutexes
- **Grafos dirigidos**: Soporte para dependencias complejas entre nodos
- **Cancelación responsiva**: Context-aware con timeouts y cancelación
- **Sistema de eventos**: Streaming de eventos en tiempo real
- **Extensible**: Fácil creación de nuevos tipos de nodos

## 📦 Packages

### `pkg/core`
- **State**: Contenedor thread-safe para datos compartidos
- **Graph**: Manejo de grafos dirigidos con ordenamiento topológico
- **Orchestrator**: Motor de ejecución principal
- **Interfaces**: Definiciones para extensibilidad

### `pkg/nodes`
- **ClassifierNode**: Integración con sistemas de clasificación
- **ConditionalNode**: Ejecución condicional basada en estado
- **ParallelNode**: Ejecución paralela de múltiples acciones
- **DelayNode**: Pausas controladas en workflows

### `pkg/agents`
- **AIClassifier**: Clasificación inteligente con OpenAI
- **BasicClassifier**: Clasificación por palabras clave
- **Types**: Tipos comunes para agentes

## 🛠️ Desarrollo

**Ejecutar la aplicación:**
```bash
go run cmd/orchestrator/*.go
```

**Ejecutar tests:**
```bash
go test ./test/...
```

**Scripts de desarrollo:**
```bash
./scripts/run.sh         # Ejecutar demos
./scripts/run.sh test    # Ejecutar tests
```

## 📖 Documentación

Ver `docs/CLAUDE.md` para guía detallada de desarrollo.

## 🧪 Ejemplos

Los ejemplos están en `internal/examples/` y demuestran:
- Workflows completos con clasificación y respuesta
- Ejecución concurrente de nodos
- Manejo de eventos en tiempo real
- Nodos condicionales y paralelos