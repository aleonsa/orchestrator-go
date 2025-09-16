#!/bin/bash

# Script de conveniencia para ejecutar el orquestador
# Uso: ./run.sh [test|demo]

case "${1:-demo}" in
    "test")
        echo "🧪 Ejecutando tests..."
        go test ./test/... -v
        ;;
    "demo")
        echo "🚀 Ejecutando demo del orquestrador..."
        go run cmd/orchestrator/*.go
        ;;
    "help")
        echo "Uso: $0 [test|demo|help]"
        echo "  demo (default): Ejecuta las demostraciones del orquestrador"
        echo "  test: Ejecuta todos los tests"
        echo "  help: Muestra esta ayuda"
        ;;
    *)
        echo "❌ Opción no válida: $1"
        echo "Usa: $0 help para ver las opciones disponibles"
        exit 1
        ;;
esac