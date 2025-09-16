package agents

import "strings"

// ClassifyQuery determina qué tipo de consulta es usando clasificación básica por palabras clave
func ClassifyQuery(query string) QueryType {
	// Convertir a minúsculas para comparación
	lowQuery := strings.ToLower(query)

	// Palabras clave para FAQ
	faqKeywords := []string{"horarios", "envios", "devoluciones", "contacto", "devolver", "horario", "producto"}

	// Palabras clave para pagos
	paymentKeywords := []string{"txn", "ord", "pago", "cobro", "cobraron", "transaccion", "dinero", "precio"}

	// Revisar si contiene palabras de pago
	for _, keyword := range paymentKeywords {
		if strings.Contains(lowQuery, keyword) {
			return Payment
		}
	}

	// Revisar si contiene palabras de FAQ
	for _, keyword := range faqKeywords {
		if strings.Contains(lowQuery, keyword) {
			return FAQ
		}
	}

	// Por defecto, escalar a humano
	return Escalate
}