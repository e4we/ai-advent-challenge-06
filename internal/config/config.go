package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config содержит всю конфигурацию агента.
type Config struct {
	APIKey       string
	Model        string
	MaxTokens    int
	Temperature  *float64
	Timeout      time.Duration
	SystemPrompt string
	Streaming    bool
}

const (
	defaultModel     = "claude-haiku-4-5"
	defaultMaxTokens = 512
	defaultTimeout   = 60 * time.Second
	defaultStreaming  = true
)

// Load загружает конфигурацию: сначала .env, потом переменные окружения.
// Приоритет: env vars > .env > дефолты.
func Load() (*Config, error) {
	if err := LoadDotenv(".env"); err != nil {
		return nil, fmt.Errorf("ошибка загрузки .env: %w", err)
	}

	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf(
			"переменная ANTHROPIC_API_KEY не задана\n" +
				"Создайте файл .env с ключом API или установите переменную окружения",
		)
	}

	model := envDefault("AGENT_MODEL", defaultModel)

	maxTokens := defaultMaxTokens
	if v := os.Getenv("AGENT_MAX_TOKENS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return nil, fmt.Errorf("неверное значение AGENT_MAX_TOKENS=%q: ожидается положительное число", v)
		}
		maxTokens = n
	}

	var temperature *float64
	if v := os.Getenv("AGENT_TEMPERATURE"); v != "" {
		t, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return nil, fmt.Errorf("неверное значение AGENT_TEMPERATURE=%q: %w", v, err)
		}
		temperature = &t
	}

	timeout := defaultTimeout
	if v := os.Getenv("AGENT_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("неверное значение AGENT_TIMEOUT=%q: %w", v, err)
		}
		timeout = d
	}

	systemPrompt := os.Getenv("AGENT_SYSTEM_PROMPT")

	streaming := defaultStreaming
	if v := os.Getenv("AGENT_STREAMING"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return nil, fmt.Errorf("неверное значение AGENT_STREAMING=%q: ожидается true/false", v)
		}
		streaming = b
	}

	return &Config{
		APIKey:       apiKey,
		Model:        model,
		MaxTokens:    maxTokens,
		Temperature:  temperature,
		Timeout:      timeout,
		SystemPrompt: systemPrompt,
		Streaming:    streaming,
	}, nil
}

func envDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
