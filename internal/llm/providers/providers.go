// Package providers is the one place that knows every LLM adapter. The rest of
// the application depends on llm.Generator alone; to support another LLM, write
// an adapter next to anthropic and openaicompat and add it to Registry.
package providers

import (
	"dont-panic-type/internal/llm"
	"dont-panic-type/internal/llm/anthropic"
	"dont-panic-type/internal/llm/openaicompat"
)

// Registry returns the providers of the application. The first is the default
// when nothing says which to use; it also keeps the "ant auth login" profile
// working when no key is set.
func Registry() *llm.Registry {
	return llm.NewRegistry(anthropic.Provider, openaicompat.OpenCode, openaicompat.OpenRouter, openaicompat.Custom)
}

// FromEnv builds the Generator from LLM_API_KEY and the other LLM_* variables.
// model is the --model flag, empty if not given.
func FromEnv(model string) (llm.Generator, error) {
	return Registry().New(llm.ConfigFromEnv(model))
}
