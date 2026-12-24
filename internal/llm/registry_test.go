package llm

import (
	"context"
	"os"
	"strings"
	"testing"
)

// TestMain cuts the tests off from the keys of the user.
func TestMain(m *testing.M) {
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "LLM_") || strings.HasPrefix(name, "FAKE_") {
			os.Unsetenv(name)
		}
	}
	os.Exit(m.Run())
}

// named is a Generator that says which provider built it.
type named struct {
	provider string
	cfg      Config
}

func (n named) Status(context.Context) Status { return Status{Model: n.cfg.Model} }
func (named) ValidModel(string) bool          { return true }
func (named) Generate(context.Context, string, Prompt) (string, error) {
	return "", nil
}

func fake(name string, keyEnv []string, owns func(string) bool) Provider {
	return Provider{Name: name, KeyEnv: keyEnv, OwnsKey: owns,
		New: func(cfg Config) (Generator, error) { return named{name, cfg}, nil }}
}

func testRegistry() *Registry {
	return NewRegistry(
		fake("alpha", []string{"FAKE_ALPHA_KEY"}, func(k string) bool { return strings.HasPrefix(k, "a-") }),
		fake("beta", []string{"FAKE_BETA_KEY"}, nil), // takes the tokens nobody claims
		fake("gamma", nil, func(string) bool { return false }),
	)
}

func TestRegistryChoice(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		cfg  Config
		want string
		key  string
	}{
		{"nothing: the first", nil, Config{}, "alpha", ""},
		{"named", nil, Config{Provider: "gamma"}, "gamma", ""},
		{"name beats the format of the token", nil, Config{Provider: "beta", APIKey: "a-1"}, "beta", "a-1"},
		{"token that alpha owns", nil, Config{APIKey: "a-1"}, "alpha", "a-1"},
		{"token nobody owns", nil, Config{APIKey: "zzz"}, "beta", "zzz"},
		{"own variable of a provider", map[string]string{"FAKE_BETA_KEY": "b"}, Config{}, "beta", "b"},
		{"first own variable wins", map[string]string{"FAKE_BETA_KEY": "b", "FAKE_ALPHA_KEY": "a"}, Config{}, "alpha", "a"},
		{"token beats the variables", map[string]string{"FAKE_ALPHA_KEY": "a"}, Config{APIKey: "zzz"}, "beta", "zzz"},
		{"named provider reads its variable", map[string]string{"FAKE_BETA_KEY": "b"}, Config{Provider: "beta"}, "beta", "b"},
		{"named provider ignores others' variables", map[string]string{"FAKE_ALPHA_KEY": "a"}, Config{Provider: "beta"}, "beta", ""},
		{"settings reach the adapter", nil, Config{APIKey: "zzz", Model: "m", BaseURL: "http://x"}, "beta", "zzz"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			g, err := testRegistry().New(tt.cfg)
			if err != nil {
				t.Fatal(err)
			}
			got := g.(named)
			if got.provider != tt.want || got.cfg.APIKey != tt.key {
				t.Errorf("got %s with key %q, want %s with %q", got.provider, got.cfg.APIKey, tt.want, tt.key)
			}
			if got.cfg.Model != tt.cfg.Model || got.cfg.BaseURL != tt.cfg.BaseURL {
				t.Errorf("config changed on the way: %+v", got.cfg)
			}
		})
	}
}

func TestRegistryErrors(t *testing.T) {
	if _, err := testRegistry().New(Config{Provider: "delta"}); err == nil ||
		!strings.Contains(err.Error(), "alpha, beta, gamma") {
		t.Errorf("error = %v", err)
	}
	if _, err := NewRegistry().New(Config{}); err == nil {
		t.Error("an empty registry built a generator")
	}
	// A key that nobody can own still goes to the default, not to a panic.
	only := NewRegistry(fake("solo", nil, func(string) bool { return false }))
	if g, err := only.New(Config{APIKey: "x"}); err != nil || g.(named).provider != "solo" {
		t.Errorf("got %v, %v", g, err)
	}
}

func TestRegistryRejectsBadProviders(t *testing.T) {
	for name, ps := range map[string][]Provider{
		"duplicate": {fake("a", nil, nil), fake("a", nil, nil)},
		"no name":   {fake("", nil, nil)},
		"no New":    {{Name: "a"}},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()
			NewRegistry(ps...)
		})
	}
}

func TestConfigFromEnv(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		flag string
		want Config
	}{
		{"nothing", nil, "", Config{}},
		{"token only", map[string]string{"LLM_API_KEY": " tok "}, "", Config{APIKey: "tok"}},
		{"everything", map[string]string{
			"LLM_PROVIDER": " OpenCode ", "LLM_API_KEY": "k", "LLM_BASE_URL": "http://x", "LLM_MODEL": "m",
		}, "", Config{Provider: "opencode", APIKey: "k", BaseURL: "http://x", Model: "m"}},
		{"flag wins", map[string]string{"LLM_MODEL": "env"}, "flag", Config{Model: "flag"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			if got := ConfigFromEnv(tt.flag); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
