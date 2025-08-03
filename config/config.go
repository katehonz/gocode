package config

import (
	"os"
	"strings"
)

type Config struct {
	OllamaHost string
	OllamaPort string
	OllamaURL  string
	ModelName  string
	Language   string
	Debug      bool
}

var DefaultModels = map[string]string{
	"qwen":    "qwen3",
	"llama":   "llama3.2",
	"gemma":   "gemma2:2b",
	"mistral": "mistral",
	"phi":     "phi3",
}

func New() *Config {
	cfg := &Config{
		OllamaHost: getEnv("OLLAMA_HOST", "127.0.0.1"),
		OllamaPort: getEnv("OLLAMA_PORT", "11434"),
		ModelName:  getEnv("OLLAMA_MODEL", "qwen3"),
		Language:   getEnv("LANGUAGE", "english"),
		Debug:      getEnvBool("DEBUG", false),
	}
	
	// Build full URL from host and port
	cfg.OllamaURL = "http://" + cfg.OllamaHost + ":" + cfg.OllamaPort
	
	// Check build-time model selection
	if buildModel := getBuildModel(); buildModel != "" {
		cfg.ModelName = buildModel
	}
	
	return cfg
}

func getBuildModel() string {
	// This will be set during compilation with -ldflags
	return BuildModel
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return strings.ToLower(value) == "true" || value == "1"
}

// Build-time variable set via ldflags
var BuildModel string