package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	OllamaHost    string
	OllamaPort    string
	OllamaURL     string
	ModelName     string
	Language      string
	TimeoutSecs   int
	Debug         bool
}

var DefaultModels = map[string]string{
	"qwen":    "qwen3",
	"llama":   "llama3.2",
	"gemma":   "gemma2:2b",
	"mistral": "mistral",
	"phi":     "phi3",
}

// Models that support function calling/tools
var ModelsWithToolsSupport = map[string]bool{
	"llama3.2":        true,
	"llama3.2:1b":     true,
	"llama3.2:3b":     true,
	"llama3.2:latest": true,
	"qwen2.5-coder":   true,
	"mistral":         true,
	"mistral:latest":  true,
}

func New() *Config {
	cfg := &Config{
		OllamaHost:  getEnv("OLLAMA_HOST", "127.0.0.1"),
		OllamaPort:  getEnv("OLLAMA_PORT", "11434"),
		ModelName:   getEnv("OLLAMA_MODEL", "qwen3-coder:latest"),
		Language:    getEnv("LANGUAGE", "english"),
		TimeoutSecs: getEnvInt("OLLAMA_TIMEOUT", 300), // 5 minutes default
		Debug:       getEnvBool("DEBUG", false),
	}
	
	// Build full URL from host and port
	cfg.OllamaURL = "http://" + cfg.OllamaHost + ":" + cfg.OllamaPort
	
	// Check build-time model selection
	if buildModel := getBuildModel(); buildModel != "" {
		cfg.ModelName = buildModel
	}
	
	return cfg
}

// SupportsTools checks if the current model supports function calling
func (c *Config) SupportsTools() bool {
	return ModelsWithToolsSupport[c.ModelName]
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

func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	if intValue, err := strconv.Atoi(value); err == nil {
		return intValue
	}
	return defaultValue
}

// Build-time variable set via ldflags
var BuildModel string