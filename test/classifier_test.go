package main

import (
	"context"
	"os"
	"testing"
)

func TestAIClassifier_ClassifyQuerySmart(t *testing.T) {
	// Tests que funcionan sin API key real (usan fallback)
	tests := []struct {
		name     string
		query    string
		expected QueryType
	}{
		{"Fallback FAQ - horarios", "¿Cuáles son sus horarios?", FAQ},
		{"Fallback Payment - transacción", "Estado de TXN001", Payment},
		{"Fallback Escalate - supervisor", "Hablar con supervisor", Escalate},
	}

	// Crear clasificador con API key inválida para probar fallback
	classifier := NewAIClassifier("invalid_key")

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := classifier.ClassifyQuerySmart(test.query)
			if result != test.expected {
				t.Errorf("ClassifyQuerySmart(%q) = %v; want %v", test.query, result, test.expected)
			}
		})
	}
}

func TestAIClassifier_NewAIClassifier(t *testing.T) {
	apiKey := "test_key"
	classifier := NewAIClassifier(apiKey)
	
	if classifier == nil {
		t.Error("NewAIClassifier() returned nil")
	}
	
	if classifier.client == nil {
		t.Error("NewAIClassifier() created classifier with nil client")
	}
}

// Test para verificar que el fallback funciona cuando OpenAI falla
func TestAIClassifier_FallbackBehavior(t *testing.T) {
	classifier := NewAIClassifier("definitely_invalid_key")
	
	query := "¿Cuáles son sus horarios?"
	result := classifier.ClassifyQuerySmart(query)
	
	// Debería usar el clasificador básico como fallback
	expected := ClassifyQuery(query)
	if result != expected {
		t.Errorf("Fallback failed: got %v, want %v", result, expected)
	}
}

// Test manual para probar con API key real (se salta si no está disponible)
func TestAIClassifier_WithRealAPI(t *testing.T) {
	apiKey := os.Getenv("OPENAI_API_KEY") // Lee de variable de entorno
	
	// Skip test si no queremos usar la API real durante tests
	if testing.Short() {
		t.Skip("Skipping API test in short mode")
	}
	
	classifier := NewAIClassifier(apiKey)
	ctx := context.Background()
	
	// Test con consulta ambigua que debería ser mejor con IA
	query := "Quiero cancelar mi suscripción premium"
	result, err := classifier.ClassifyQueryAI(ctx, query)
	
	if err != nil {
		t.Logf("API test failed (expected if no credits): %v", err)
		return
	}
	
	// La IA debería clasificar esto mejor que el básico
	if result == "" {
		t.Error("ClassifyQueryAI returned empty result")
	}
	
	t.Logf("AI classified '%s' as: %s", query, result)
}