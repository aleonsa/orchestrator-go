package agents

// QueryType representa el tipo de consulta del usuario
type QueryType string

// Constantes para los tipos de consulta
const (
	FAQ      QueryType = "faq"
	Payment  QueryType = "payment"
	Escalate QueryType = "escalate"
)