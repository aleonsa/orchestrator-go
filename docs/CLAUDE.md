# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a Go-based orchestrator system inspired by LangGraph that combines a chatbot query classifier with a powerful state machine and graph execution engine. The system leverages Go's concurrency features (goroutines, channels, context) to create a highly efficient workflow orchestrator.

## Commands

**Build and Run:**
```bash
go run cmd/orchestrator/*.go                                      # Run main application
# OR use convenience script:
./scripts/run.sh                                                  # Run demos (default)
./scripts/run.sh demo                                             # Run demos explicitly
```

**Run Tests:**
```bash
go test ./test/...           # Run all tests
go test ./test/... -v        # Verbose output
go test ./test/... -short    # Skip API tests and long-running tests
go test ./test/... -run TestOrchestrator # Run specific tests
# OR use convenience script:
./scripts/run.sh test        # Run all tests
```

**Install Dependencies:**
```bash
go mod tidy
```

## Architecture

### Core Systems

1. **Query Classification System**: Original chatbot classifier with basic keyword matching and AI-enhanced classification
2. **Orchestrator Engine**: State machine and graph execution engine for complex workflows

### Orchestrator Components

**State Management** (`orchestrator.go:8-52`):
- `State`: Thread-safe state container with RWMutex for concurrent access
- `Event`: System events with timestamps for monitoring
- Atomic updates and safe concurrent read/write operations

**Node System** (`orchestrator.go:70-105`):
- `Node` interface: Defines executable workflow units
- `BaseNode`: Common functionality for all node types
- Node status tracking: pending, running, completed, failed, skipped

**Graph Execution** (`orchestrator.go:107-158`):
- `Graph`: Manages nodes and edges with configurable concurrency
- Topological sorting for correct execution order
- Dependency resolution and parallel execution

**Orchestration Engine** (`orchestrator.go:175-320`):
- `Orchestrator`: Main execution engine
- Concurrent node execution with semaphore-based concurrency control
- Context-aware cancellation and timeout handling
- Real-time event emission and error collection

### Specialized Node Types (`nodes.go`)

- **ClassifierNode**: Integrates query classification with the orchestrator
- **ResponseGeneratorNode**: Generates responses based on classifications
- **ConditionalNode**: Executes based on state conditions
- **ParallelNode**: Runs multiple actions concurrently
- **DelayNode**: Introduces controlled delays
- **LoggerNode**: State logging and monitoring

### Go Concurrency Features Utilized

1. **Goroutines**: Each node executes in its own goroutine for true parallelism
2. **Channels**: Event streaming and error collection across goroutines
3. **Context**: Cancellation propagation and timeout handling
4. **WaitGroups**: Synchronization of concurrent node execution
5. **Mutexes**: Thread-safe state access and status updates
6. **Semaphores**: Concurrency limiting to prevent resource exhaustion

### Key Benefits of Go Implementation

- **Performance**: Concurrent execution reduces total workflow time
- **Scalability**: Configurable concurrency limits prevent resource overload
- **Reliability**: Context cancellation ensures responsive timeout handling
- **Safety**: Thread-safe state management prevents race conditions
- **Monitoring**: Real-time event streaming for observability

## Dependencies

- `github.com/sashabaranov/go-openai v1.41.1`: OpenAI API client

## Testing

Comprehensive test suite covering:
- `main_test.go`: Basic keyword classifier tests
- `classifier_test.go`: AI classifier with fallback behavior
- `orchestrator_test.go`: Orchestrator engine, concurrency, cancellation, and node types

## Usage Examples

The `example.go` file demonstrates:
1. **RunOrchestatorExample()**: Complete workflow with classification, response generation, and conditional processing
2. **DemoConcurrency()**: Parallel node execution with timing analysis
3. **DemoEventHandling()**: Real-time event monitoring during execution

Run examples with: `go run *.go`