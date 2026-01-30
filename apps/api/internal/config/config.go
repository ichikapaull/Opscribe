package config

import (
	"os"
)

// Config holds all configuration for the application
type Config struct {
	// Database
	DatabaseURL string

	// JWT
	JWTSecret     string
	JWTExpiration string

	// CORS
	CorsOrigins string

	// AI Providers (default settings, users can override per org)
	OpenAIAPIKey    string
	AnthropicAPIKey string
	OllamaURL       string
}

// Load reads configuration from environment variables
func Load() *Config {
	return &Config{
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://opscribe:opscribe@localhost:5432/opscribe?sslmode=disable"),
		JWTSecret:       getEnv("JWT_SECRET", "change-me-in-production"),
		JWTExpiration:   getEnv("JWT_EXPIRATION", "24h"),
		CorsOrigins:     getEnv("CORS_ORIGINS", "http://localhost:3000"),
		OpenAIAPIKey:    getEnv("OPENAI_API_KEY", ""),
		AnthropicAPIKey: getEnv("ANTHROPIC_API_KEY", ""),
		OllamaURL:       getEnv("OLLAMA_URL", "http://localhost:11434"),
	}
}

// Helper to get env with default
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
