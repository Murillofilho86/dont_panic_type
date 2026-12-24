// Package llm writes practice text with a language model. It is the port of the
// application: Generator says what the app needs, and knows no provider.
// Adapters live in their own packages (anthropic, openaicompat) and are chosen
// by a Registry, so the app, the server and the tests never name an LLM.
// It works like a repository: the app asks for text, the adapter decides how.
package llm

import (
	"context"
	"errors"
)

var (
	// ErrUnavailable means there are no credentials or the API rejected them.
	// Providers wrap it with a hint that names the variable to set.
	ErrUnavailable = errors.New("the LLM credentials are missing or were rejected")
	// ErrTimeout means the text did not arrive in time.
	ErrTimeout = errors.New("the LLM API timed out")
)

// Status says whether text can be generated, with which model, and who gets the
// prompts, résumé included.
type Status struct {
	Available bool   `json:"available"`
	Model     string `json:"model"`
	// Recipient is shown in the privacy notice: the name of the provider, or the
	// host when the requests go to any address but the provider's own.
	Recipient string `json:"recipient"`
}

// Prompt is one request: the instructions, and the data they apply to.
type Prompt struct {
	System string // written by the app
	User   string // holds what the user typed, including the résumé
}

// Generator turns a prompt into text. It is the only thing the app knows about
// language models, so any provider that implements it can be used.
type Generator interface {
	Status(ctx context.Context) Status
	// ValidModel reports whether model is an id this provider can be asked for.
	ValidModel(model string) bool
	// Generate answers prompt with model, or with the default model if empty.
	Generate(ctx context.Context, model string, prompt Prompt) (string, error)
}
