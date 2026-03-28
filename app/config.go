package main

import (
	"errors"
	"os"
)

const defaultBaseURL = "https://openrouter.ai/api/v1"
const defaultModel = "anthropic/claude-haiku-4.5"

type Config struct {
	APIKey  string
	BaseURL string
	Model   string
}

func loadConfig() (Config, error) {
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		return Config{}, errors.New("env variable OPENROUTER_API_KEY not set")
	}

	baseURL := os.Getenv("OPENROUTER_BASE_URL")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	return Config{
		APIKey:  apiKey,
		BaseURL: baseURL,
		Model:   defaultModel,
	}, nil
}
