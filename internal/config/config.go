package config

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Config holds all configuration for the commit message generator
type Config struct {
	APIKey        string  // OpenRouter API key
	Model         string  // AI model in OpenRouter format (e.g., "google/gemini-2.0-flash-001")
	Temperature   float32 // Controls randomness (0.0-1.0)
	MaxDiffTokens int     // Maximum tokens for diff content
}

// DefaultConfig returns sensible defaults
func DefaultConfig() *Config {
	return &Config{
		Model:         "minimax/minimax-m2.1",
		Temperature:   0.2,
		MaxDiffTokens: 8000,
	}
}

// Load loads configuration from environment variables or config file
func Load() (*Config, error) {
	cfg := DefaultConfig()

	// Try environment variable first
	apiKey := os.Getenv("OPENROUTER_API_KEY")

	// If not in env, try config file
	if apiKey == "" {
		apiKey = loadFromConfigFile()
	}

	if apiKey == "" {
		return nil, errors.New("API key not found. Set it via:\n  1. CLI (saved): gcm config set-key YOUR_OPENROUTER_KEY\n  2. Environment (session): set OPENROUTER_API_KEY=your-key\n\nGet your key at https://openrouter.ai/keys")
	}
	cfg.APIKey = apiKey

	// Optional: override model from env
	if model := os.Getenv("GCM_MODEL"); model != "" {
		cfg.Model = model
	}

	return cfg, nil
}

// loadFromConfigFile tries to load API key from ~/.gcm/config
func loadFromConfigFile() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	configPath := filepath.Join(homeDir, ".gcm", "config")
	file, err := os.Open(configPath)
	if err != nil {
		return ""
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip comments and empty lines
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse KEY=VALUE
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 && strings.TrimSpace(parts[0]) == "OPENROUTER_API_KEY" {
			return strings.TrimSpace(parts[1])
		}
	}

	return ""
}

// GetConfigPath returns the path to the config file
func GetConfigPath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(homeDir, ".gcm", "config")
}

// SaveAPIKey saves the API key to the config file
func SaveAPIKey(apiKey string) error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	configDir := filepath.Join(homeDir, ".gcm")

	// Create directory if it doesn't exist
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}

	configPath := filepath.Join(configDir, "config")
	content := "# GCM Configuration (OpenRouter)\nOPENROUTER_API_KEY=" + apiKey + "\n"

	return os.WriteFile(configPath, []byte(content), 0600)
}
