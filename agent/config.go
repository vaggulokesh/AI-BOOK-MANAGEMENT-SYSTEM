package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Config struct {
	Environment   string        `json:"environment"`
	LLMProvider   string        `json:"llm_provider"`
	APIKey        string        `json:"api_key"`
	BaseURL       string        `json:"base_url"`
	ModelName     string        `json:"model_name"`
	Temperature   float64       `json:"temperature"`
	MaxTokens     int           `json:"max_tokens"`
	Timeout       time.Duration `json:"timeout"`
	MaxIterations int           `json:"max_iterations"`
	DatabaseURL   string        `json:"database_url"`
	LogLevel      string        `json:"log_level"`
}

func LoadConfig(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file %s: %w", path, err)
	}
	defer file.Close()

	cfg := &Config{}
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(cfg); err != nil {
		return nil, fmt.Errorf("failed to decode json config: %w", err)
	}

	cfg.applyEnvOverrides()
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

func DefaultConfig() *Config {
	return &Config{
		Environment:   "development",
		LLMProvider:   "openai",
		APIKey:        os.Getenv("OPENAI_API_KEY"),
		BaseURL:       "https://api.openai.com/v1",
		ModelName:     "gpt-4o",
		Temperature:   0.2,
		MaxTokens:     2048,
		Timeout:       30 * time.Second,
		MaxIterations: 10,
		DatabaseURL:   "memory://localhost",
		LogLevel:      "INFO",
	}
}

func (c *Config) applyEnvOverrides() {
	if apiKey := os.Getenv("AGENT_API_KEY"); apiKey != "" {
		c.APIKey = apiKey
	}
	if env := os.Getenv("APP_ENV"); env != "" {
		c.Environment = env
	}
	if model := os.Getenv("LLM_MODEL"); model != "" {
		c.ModelName = model
	}
}

func (c *Config) Validate() error {
	if c.APIKey == "" && c.LLMProvider != "mock" {
		return fmt.Errorf("APIKey is required for provider %s", c.LLMProvider)
	}
	if c.MaxIterations <= 0 {
		return fmt.Errorf("MaxIterations must be greater than zero")
	}
	if c.Timeout <= 0 {
		return fmt.Errorf("Timeout must be a positive duration")
	}
	return nil
}