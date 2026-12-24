package providers

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"dont-panic-type/internal/llm"
	"dont-panic-type/internal/llm/anthropic"
	"dont-panic-type/internal/llm/openaicompat"
)

// TestMain cuts the tests off from the keys, profiles and addresses of the user.
func TestMain(m *testing.M) {
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "ANTHROPIC_") || strings.HasPrefix(name, "LLM_") ||
			name == "OPENCODE_API_KEY" || name == "OPENROUTER_API_KEY" {
			os.Unsetenv(name)
		}
	}
	home, _ := os.MkdirTemp("", "dont-panic-type-home-*")
	os.Setenv("HOME", home)
	os.Setenv("XDG_CONFIG_HOME", home+"/.config")
	os.Setenv("ANTHROPIC_BASE_URL", "http://127.0.0.1:1")
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}

type seen struct {
	mu   sync.Mutex
	path string
	auth string
}

func (s *seen) get() (string, string) { s.mu.Lock(); defer s.mu.Unlock(); return s.path, s.auth }

func serve(t *testing.T, body string) (*httptest.Server, *seen) {
	t.Helper()
	s := &seen{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		s.mu.Lock()
		s.path, s.auth = r.URL.Path, r.Header.Get("Authorization")
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv, s
}

var prompt = llm.Prompt{System: "s", User: "u"}

func TestRegistryHasEveryAdapter(t *testing.T) {
	if got := strings.Join(Registry().Names(), ","); got != "anthropic,opencode,openrouter,openai" {
		t.Errorf("providers = %s", got)
	}
}

// TestSwitchByToken is the point of the pattern: the same code, another token,
// another LLM.
func TestSwitchByToken(t *testing.T) {
	claude, claudeSeen := serve(t, `{"id":"m","type":"message","role":"assistant","model":"claude-opus-5-5",`+
		`"stop_reason":"end_turn","content":[{"type":"text","text":"From Claude."}],"usage":{"input_tokens":1,"output_tokens":1}}`)
	zen, zenSeen := serve(t, `{"choices":[{"finish_reason":"stop","message":{"content":"From Zen."}}]}`)
	t.Setenv("ANTHROPIC_BASE_URL", claude.URL)
	t.Setenv("LLM_BASE_URL", "") // each token uses the address of its provider

	t.Run("anthropic token", func(t *testing.T) {
		t.Setenv("LLM_API_KEY", "sk-ant-token")
		g, err := FromEnv("")
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := g.(*anthropic.Anthropic); !ok {
			t.Fatalf("got %T", g)
		}
		if text, err := g.Generate(context.Background(), "", prompt); err != nil || text != "From Claude." {
			t.Errorf("got %q, %v", text, err)
		}
		if path, _ := claudeSeen.get(); path != "/v1/messages" {
			t.Errorf("path = %q", path)
		}
	})

	t.Run("other token", func(t *testing.T) {
		t.Setenv("LLM_API_KEY", "zen-token")
		t.Setenv("LLM_BASE_URL", zen.URL+"/v1") // stands for https://opencode.ai/zen/v1
		g, err := FromEnv("")
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := g.(*openaicompat.OpenAICompat); !ok {
			t.Fatalf("got %T", g)
		}
		if text, err := g.Generate(context.Background(), "", prompt); err != nil || text != "From Zen." {
			t.Errorf("got %q, %v", text, err)
		}
		if path, auth := zenSeen.get(); path != "/v1/chat/completions" || auth != "Bearer zen-token" {
			t.Errorf("path = %q, auth = %q", path, auth)
		}
	})

	t.Run("variable of the provider", func(t *testing.T) {
		t.Setenv("OPENCODE_API_KEY", "zen-token")
		g, err := FromEnv("")
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := g.(*openaicompat.OpenAICompat); !ok {
			t.Fatalf("got %T", g)
		}
	})
}

// A key must never reach another provider than its own.
func TestKeysReachTheirProvider(t *testing.T) {
	canceled, cancel := context.WithCancel(context.Background())
	cancel() // so that nothing is sent
	tests := []struct {
		name, want, model string
		env               map[string]string
	}{
		{"OpenRouter key", "OpenRouter", "openrouter/free", map[string]string{"LLM_API_KEY": "sk-or-v1-fake"}},
		{"OpenRouter key and model", "OpenRouter", "vendor/model:free",
			map[string]string{"LLM_API_KEY": "sk-or-v1-fake", "LLM_MODEL": "vendor/model:free"}},
		{"OpenRouter's own variable", "OpenRouter", "openrouter/free", map[string]string{"OPENROUTER_API_KEY": "sk-or-v1-fake"}},
		{"OpenRouter by name", "OpenRouter", "openrouter/free", map[string]string{"LLM_PROVIDER": "openrouter", "LLM_API_KEY": "k"}},
		{"as a custom address", "OpenRouter", "vendor/model", map[string]string{"LLM_PROVIDER": "openai",
			"LLM_BASE_URL": "https://openrouter.ai/api/v1", "LLM_MODEL": "vendor/model", "LLM_API_KEY": "sk-or-v1-fake"}},
		{"key of no known format", "OpenCode", "kimi-k2", map[string]string{"LLM_API_KEY": "zen-token"}},
		{"OpenAI key without a provider", "OpenCode", "kimi-k2", map[string]string{"LLM_API_KEY": "sk-proj-fake"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			g, err := FromEnv("")
			if err != nil {
				t.Fatal(err)
			}
			if st := g.Status(canceled); st.Recipient != tt.want || st.Model != tt.model {
				t.Errorf("status = %+v, want %s with %s", st, tt.want, tt.model)
			}
		})
	}
}

func TestCustomProvider(t *testing.T) {
	t.Setenv("LLM_PROVIDER", "openai")
	if _, err := FromEnv(""); err == nil || !strings.Contains(err.Error(), "LLM_BASE_URL") {
		t.Errorf("error = %v", err)
	}
	t.Setenv("LLM_BASE_URL", "http://127.0.0.1:1/v1")
	if _, err := FromEnv(""); err == nil || !strings.Contains(err.Error(), "LLM_MODEL") {
		t.Errorf("error = %v", err)
	}
	g, err := FromEnv("local-model")
	if err != nil || g.Status(context.Background()).Model != "local-model" {
		t.Errorf("got %v, %v", g, err)
	}
}

func TestNoCredentials(t *testing.T) {
	g, err := FromEnv("")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.Generate(context.Background(), "", prompt); err == nil ||
		!strings.Contains(err.Error(), "LLM_API_KEY") {
		t.Errorf("error = %v", err)
	}
}
