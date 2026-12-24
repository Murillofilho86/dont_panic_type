package llm

import (
	"fmt"
	"os"
	"strings"
)

// Factory builds the Generator of one provider from the configuration.
type Factory func(cfg Config) (Generator, error)

// Provider describes one adapter to the Registry. The application never sees
// it: it only sees the Generator that New returns.
type Provider struct {
	Name string  // used in LLM_PROVIDER
	New  Factory // builds the adapter

	// KeyEnv lists the variables where this provider's own tools keep its key,
	// such as ANTHROPIC_API_KEY. They are read when LLM_API_KEY is empty.
	KeyEnv []string

	// OwnsKey tells whether a token belongs to this provider, by its format. A
	// nil OwnsKey means any token that no other provider claims.
	OwnsKey func(key string) bool
}

// Registry knows the providers and chooses one, the way a repository
// factory chooses a store. Adding a provider is one new Provider in
// NewRegistry, in the one place that assembles the application.
type Registry struct {
	providers []Provider
}

// NewRegistry registers providers. The first is the default: it is used when
// nothing says which one to use. A provider with no name, or a name that is
// taken, is a programming error.
func NewRegistry(providers ...Provider) *Registry {
	seen := map[string]bool{}
	for _, p := range providers {
		if p.Name == "" || p.New == nil || seen[p.Name] {
			panic(fmt.Sprintf("llm: invalid or duplicate provider %q", p.Name))
		}
		seen[p.Name] = true
	}
	return &Registry{providers: providers}
}

// Names lists the registered providers, default first.
func (r *Registry) Names() []string {
	names := make([]string, len(r.providers))
	for i, p := range r.providers {
		names[i] = p.Name
	}
	return names
}

// New builds the Generator for cfg. The provider is, in this order:
//
//  1. the one named by cfg.Provider;
//  2. the one that owns the token cfg.APIKey, by its format; a provider with no
//     such rule takes the tokens nobody claims;
//  3. the first provider whose own key variable, such as ANTHROPIC_API_KEY, is set;
//  4. the first registered provider, which looks for credentials by itself.
//
// Provider names the choice outright; so does a token of a known format.
func (r *Registry) New(cfg Config) (Generator, error) {
	p, err := r.choose(&cfg)
	if err != nil {
		return nil, err
	}
	if cfg.APIKey == "" {
		cfg.APIKey = envKey(p)
	}
	return p.New(cfg)
}

func (r *Registry) choose(cfg *Config) (Provider, error) {
	if len(r.providers) == 0 {
		return Provider{}, fmt.Errorf("no LLM provider is registered")
	}
	if cfg.Provider != "" {
		for _, p := range r.providers {
			if p.Name == cfg.Provider {
				return p, nil
			}
		}
		return Provider{}, fmt.Errorf("unknown LLM_PROVIDER %q: use %s",
			cfg.Provider, strings.Join(r.Names(), ", "))
	}
	if cfg.APIKey != "" {
		for _, p := range r.providers {
			if p.OwnsKey != nil && p.OwnsKey(cfg.APIKey) {
				return p, nil
			}
		}
		for _, p := range r.providers {
			if p.OwnsKey == nil {
				return p, nil
			}
		}
		return r.providers[0], nil
	}
	for _, p := range r.providers {
		if envKey(p) != "" {
			cfg.APIKey = envKey(p)
			return p, nil
		}
	}
	return r.providers[0], nil
}

// envKey returns the first key found in the variables of p.
func envKey(p Provider) string {
	for _, name := range p.KeyEnv {
		if v := strings.TrimSpace(os.Getenv(name)); v != "" {
			return v
		}
	}
	return ""
}
