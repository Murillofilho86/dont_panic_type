// Package llm writes practice text with Claude, through the Anthropic SDK.
package llm

import (
	"context"
	"errors"
)

var (
	// ErrUnavailable means there are no credentials or the API rejected them.
	ErrUnavailable = errors.New("Anthropic credentials are missing or were rejected: " +
		"run `ant auth login` or set ANTHROPIC_API_KEY, then restart the app")
	// ErrTimeout means the text did not arrive in time.
	ErrTimeout = errors.New("the Anthropic API timed out")
)

// Status says whether text can be generated, and with which model.
type Status struct {
	Available bool   `json:"available"`
	Model     string `json:"model"`
}

// Prompt is one request: the instructions, and the data they apply to.
type Prompt struct {
	System string // written by the app
	User   string // holds what the user typed, including the résumé
}

// Generator turns a prompt into text, so the provider can be replaced.
type Generator interface {
	Status(ctx context.Context) Status
	// Generate answers prompt with model, or with the default model if empty.
	Generate(ctx context.Context, model string, prompt Prompt) (string, error)
}
