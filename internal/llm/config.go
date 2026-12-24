package llm

import (
	"os"
	"strings"
)

// Config says which provider to call and how to sign in. It holds no provider
// code: changing provider means changing these values, never the application.
type Config struct {
	Provider string // name of a registered provider; empty means: decide, see Registry.New
	APIKey   string // the token; empty means: look for the key of the provider in its own variables
	BaseURL  string // empty means the default address of the provider
	Model    string // empty means the default model of the provider
}

// ConfigFromEnv reads the configuration from the environment:
//
//	LLM_API_KEY   the token; the only value most users change
//	LLM_PROVIDER  name of a provider; optional, see Registry.New
//	LLM_MODEL     default model; optional
//	LLM_BASE_URL  API address; optional
//
// model, if not empty, is the --model flag and wins over LLM_MODEL.
func ConfigFromEnv(model string) Config {
	cfg := Config{
		Provider: strings.ToLower(strings.TrimSpace(os.Getenv("LLM_PROVIDER"))),
		APIKey:   strings.TrimSpace(os.Getenv("LLM_API_KEY")),
		BaseURL:  strings.TrimSpace(os.Getenv("LLM_BASE_URL")),
		Model:    strings.TrimSpace(os.Getenv("LLM_MODEL")),
	}
	if model != "" {
		cfg.Model = model
	}
	return cfg
}
