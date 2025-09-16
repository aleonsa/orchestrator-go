package config

import (
	"bufio"
	"os"
	"strings"
	"time"
)

// Config contiene toda la configuración de la aplicación
type Config struct {
	OpenAIAPIKey          string
	OrchestratorConcurrency int
	OrchestratorTimeout   time.Duration
	DevelopmentMode       bool
	LogLevel              string
}

// LoadConfig carga la configuración desde variables de entorno y archivo .env
func LoadConfig() *Config {
	// Cargar .env si existe
	loadEnvFile(".env")

	config := &Config{
		OpenAIAPIKey:            getEnv("OPENAI_API_KEY", ""),
		OrchestratorConcurrency: getEnvAsInt("ORCHESTRATOR_CONCURRENCY", 3),
		OrchestratorTimeout:     getEnvAsDuration("ORCHESTRATOR_TIMEOUT", 30*time.Second),
		DevelopmentMode:         getEnvAsBool("DEVELOPMENT_MODE", true),
		LogLevel:                getEnv("LOG_LEVEL", "info"),
	}

	return config
}

// loadEnvFile carga variables de un archivo .env
func loadEnvFile(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		// No es error si no existe el archivo .env
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Saltar líneas vacías y comentarios
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Dividir en clave=valor
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])

			// Solo establecer si no existe ya como variable de entorno
			if os.Getenv(key) == "" {
				os.Setenv(key, value)
			}
		}
	}
}

// getEnv obtiene una variable de entorno con un valor por defecto
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt obtiene una variable de entorno como entero
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if parsed := parseInt(value); parsed != 0 {
			return parsed
		}
	}
	return defaultValue
}

// getEnvAsBool obtiene una variable de entorno como booleano
func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return value == "true" || value == "1" || value == "yes"
	}
	return defaultValue
}

// getEnvAsDuration obtiene una variable de entorno como duración
func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

// parseInt convierte string a int de forma simple
func parseInt(s string) int {
	result := 0
	for _, char := range s {
		if char >= '0' && char <= '9' {
			result = result*10 + int(char-'0')
		} else {
			return 0 // Error parsing
		}
	}
	return result
}