package agents

import (
	"context"
	"fmt"

	"github.com/sashabaranov/go-openai"
)

// AIClassifier maneja la clasificación usando OpenAI
type AIClassifier struct {
	client *openai.Client
}

// NewAIClassifier crea un nuevo clasificador con OpenAI
func NewAIClassifier(apiKey string) *AIClassifier {
	client := openai.NewClient(apiKey)
	return &AIClassifier{client: client}
}

// ClassifyQueryAI clasifica una consulta usando OpenAI
func (c *AIClassifier) ClassifyQueryAI(ctx context.Context, query string) (QueryType, error) {
	prompt := fmt.Sprintf(`
Eres un clasificador para un chatbot de soporte al cliente. 
Clasifica la siguiente consulta en exactamente una de estas categorías:

- "faq": Preguntas frecuentes sobre horarios, envíos, devoluciones, contacto
- "payment": Consultas sobre pagos, transacciones, cobros, dinero
- "escalate": Problemas complejos que requieren atención humana

Consulta: "%s"

Responde SOLO con: faq, payment, o escalate
`, query)

	req := openai.ChatCompletionRequest{
		Model: openai.GPT3Dot5Turbo,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleUser,
				Content: prompt,
			},
		},
		MaxTokens:   10,
		Temperature: 0, // Respuestas consistentes
	}

	resp, err := c.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return "", err
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from OpenAI")
	}

	result := resp.Choices[0].Message.Content
	
	// Validar respuesta
	switch result {
	case "faq":
		return FAQ, nil
	case "payment":
		return Payment, nil
	case "escalate":
		return Escalate, nil
	default:
		// Si OpenAI devuelve algo inesperado, usar fallback
		return ClassifyQuery(query), nil
	}
}

// ClassifyQuerySmart intenta usar OpenAI, si falla usa el método básico
func (c *AIClassifier) ClassifyQuerySmart(query string) QueryType {
	ctx := context.Background()
	
	result, err := c.ClassifyQueryAI(ctx, query)
	if err != nil {
		fmt.Printf("Error con OpenAI, usando clasificador básico: %v\n", err)
		return ClassifyQuery(query)
	}
	
	return result
}