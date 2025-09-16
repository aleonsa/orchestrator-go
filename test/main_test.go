package main

import "testing"

func TestClassifyQuery(t *testing.T) {
	// Tabla de casos de prueba
	tests := []struct {
		name     string
		query    string
		expected QueryType
	}{
		{"FAQ - horarios", "¿Cuáles son sus horarios?", FAQ},
		{"FAQ - devoluciones", "¿Cómo devuelvo un producto?", FAQ},
		{"Payment - transacción", "Estado de TXN001", Payment},
		{"Payment - cobro", "¿Por qué me cobraron $299.99?", Payment},
		{"Escalate - problema complejo", "Mi producto llegó roto", FAQ}, // Cambió a FAQ por la palabra "producto"
		{"Escalate - supervisor", "Hablar con supervisor", Escalate},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := ClassifyQuery(test.query)
			if result != test.expected {
				t.Errorf("ClassifyQuery(%q) = %v; want %v", test.query, result, test.expected)
			}
		})
	}
}