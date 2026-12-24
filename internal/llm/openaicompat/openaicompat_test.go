package openaicompat

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"dont-panic-type/internal/llm"
)

var prompt = llm.Prompt{System: "Write a passage.", User: "<resume>\nPRIVATE-RESUME\n</resume>\n"}

// request is what the fake API received.
type request struct {
	method, path string
	header       http.Header
	body         map[string]any
}

// hang answers only when the client gives up.
func hang(w http.ResponseWriter, r *http.Request) {
	_, _ = io.Copy(io.Discard, r.Body)
	select {
	case <-r.Context().Done():
	case <-time.After(5 * time.Second):
	}
}

// fakeChat serves handler as an OpenAI-compatible API and returns a client for it.
func fakeChat(t *testing.T, key string, handler http.HandlerFunc) (*OpenAICompat, func() []request) {
	t.Helper()
	requests := fakeServer(t, handler)
	return New("OpenCode", serverURL(t), key, "kimi-k2"), requests
}

func TestOpenAIGenerate(t *testing.T) {
	ok := `{"choices":[{"finish_reason":"stop","message":{"content":"  Practice text.\n"}}]}`
	tests := []struct {
		name, model, body string
		status            int
		want, wantModel   string
		wantErr           string
		is                error
	}{
		{"default model", "", ok, 200, "Practice text.", "kimi-k2", "", nil},
		{"request model", "glm-4.6", ok, 200, "Practice text.", "glm-4.6", "", nil},
		{"refused", "", `{"choices":[{"finish_reason":"stop","message":{"refusal":"no"}}]}`, 200, "", "kimi-k2", "refused", nil},
		{"content filter", "", `{"choices":[{"finish_reason":"content_filter","message":{"content":"x"}}]}`, 200, "", "kimi-k2", "refused", nil},
		{"failed halfway", "", `{"choices":[{"finish_reason":"error","message":{"content":"PRIVATE-RESUME"}}]}`, 200, "", "kimi-k2", "failed before", nil},
		{"no credits", "", `{"error":"PRIVATE-RESUME"}`, 402, "", "kimi-k2", "402: the account has no credits", nil},
		{"rate limit", "", `{"error":"PRIVATE-RESUME"}`, 429, "", "kimi-k2", "429: too many requests", nil},
		{"cut off", "", `{"choices":[{"finish_reason":"length","message":{"content":"half"}}]}`, 200, "", "kimi-k2", "cut off", nil},
		{"no choices", "", `{"choices":[]}`, 200, "", "kimi-k2", "no text", nil},
		{"blank", "", `{"choices":[{"finish_reason":"stop","message":{"content":" "}}]}`, 200, "", "kimi-k2", "no text", nil},
		{"garbage", "", `<html>`, 200, "", "kimi-k2", "cannot read", nil},
		{"unauthorized", "", `{"error":"PRIVATE-RESUME"}`, 401, "", "kimi-k2", "401", llm.ErrUnavailable},
		{"forbidden", "", `{}`, 403, "", "kimi-k2", "403", llm.ErrUnavailable},
		{"gateway timeout", "", `{}`, 504, "", "kimi-k2", "504", llm.ErrTimeout},
		{"server error", "", `{"error":"PRIVATE-RESUME"}`, 500, "", "kimi-k2", "returned 500", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o, requests := fakeChat(t, "zen-key", func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			})
			text, err := o.Generate(context.Background(), tt.model, prompt)
			got := requests()
			if len(got) != 1 || got[0].method != "POST" || got[0].path != "/v1/chat/completions" {
				t.Fatalf("requests = %v", got)
			}
			if got[0].header.Get("Authorization") != "Bearer zen-key" {
				t.Error("the key was not sent as a bearer token")
			}
			if got[0].body["model"] != tt.wantModel {
				t.Errorf("model = %v, want %s", got[0].body["model"], tt.wantModel)
			}
			if len(got[0].body) != 3 || got[0].body["max_tokens"] == nil { // no tools, and nothing else either
				t.Errorf("request = %v, want model, messages and max_tokens only", got[0].body)
			}
			msgs, _ := got[0].body["messages"].([]any)
			if len(msgs) != 2 || msgs[0].(map[string]any)["role"] != "system" ||
				msgs[1].(map[string]any)["role"] != "user" ||
				!strings.Contains(msgs[1].(map[string]any)["content"].(string), "PRIVATE-RESUME") {
				t.Errorf("messages = %v", msgs)
			}
			if tt.wantErr == "" {
				if err != nil || text != tt.want {
					t.Fatalf("got %q, %v", text, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) || text != "" {
				t.Fatalf("got %q, %v; want error with %q", text, err, tt.wantErr)
			}
			if strings.Contains(err.Error(), "PRIVATE-RESUME") {
				t.Errorf("error quotes the request or response: %v", err)
			}
			if tt.is != nil && !errors.Is(err, tt.is) {
				t.Errorf("error = %v, want %v", err, tt.is)
			}
			if tt.is == nil && (errors.Is(err, llm.ErrUnavailable) || errors.Is(err, llm.ErrTimeout)) {
				t.Errorf("error = %v is classified", err)
			}
		})
	}
}

func TestOpenAINoKey(t *testing.T) {
	o, requests := fakeChat(t, "", func(http.ResponseWriter, *http.Request) {})
	if _, err := o.Generate(context.Background(), "", prompt); !errors.Is(err, llm.ErrUnavailable) ||
		!strings.Contains(err.Error(), "LLM_API_KEY") {
		t.Errorf("error = %v", err)
	}
	if o.Status(context.Background()).Available || len(requests()) != 0 {
		t.Error("asked the API without a key")
	}
}

func TestOpenAIBadModel(t *testing.T) {
	o, requests := fakeChat(t, "k", func(http.ResponseWriter, *http.Request) {})
	for _, m := range []string{"--auto", "a b", "../x", "a/../b", strings.Repeat("a", 101)} {
		if _, err := o.Generate(context.Background(), m, prompt); err == nil {
			t.Errorf("accepted model %q", m)
		}
	}
	if len(requests()) != 0 {
		t.Error("sent a request for an invalid model")
	}
	for _, m := range []string{"kimi-k2", "gpt-5", "qwen/qwen3-coder:free", "glm-4.6"} {
		if !o.ValidModel(m) {
			t.Errorf("rejected model %q", m)
		}
	}
}

func TestOpenAICancelAndTimeout(t *testing.T) {
	o, _ := fakeChat(t, "k", hang)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := o.Generate(ctx, "", prompt); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v", err)
	}
	o.Timeout = 50 * time.Millisecond
	if _, err := o.Generate(context.Background(), "", prompt); !errors.Is(err, llm.ErrTimeout) {
		t.Errorf("error = %v", err)
	}
}

func TestOpenAIStatus(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   bool
	}{
		{"listed", 200, `{"data":[{"id":"glm-4.6"},{"id":"kimi-k2"}]}`, true},
		{"not listed", 200, `{"data":[{"id":"glm-4.6"}]}`, false},
		{"no list", 200, `{"data":[]}`, true},
		{"bad key", 401, `{}`, false},
		{"down", 500, `{}`, false},
		{"garbage", 200, `<html>`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o, requests := fakeChat(t, "zen-key", func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			})
			got := o.Status(context.Background())
			host := strings.TrimPrefix(lastServer.URL, "http://")
			if want := (llm.Status{Available: tt.want, Model: "kimi-k2", Recipient: host}); got != want {
				t.Errorf("status = %v, want %v", got, want)
			}
			r := requests()
			if len(r) != 1 || r[0].method != "GET" || r[0].path != "/v1/models" ||
				r[0].header.Get("Authorization") != "Bearer zen-key" {
				t.Errorf("requests = %v", r)
			}
		})
	}
}

// The list of models of OpenRouter is public: it says nothing about the key.
func TestOpenRouterStatus(t *testing.T) {
	const listed = "vendor/model:free"
	tests := []struct {
		name, model string
		keyStatus   int
		want        bool
		paths       string
	}{
		{"good key and model", listed, 200, true, "/v1/key /v1/models"},
		{"rejected key", listed, 401, false, "/v1/key"},
		{"unknown model", "vendor/gone", 200, false, "/v1/key /v1/models"},
		{"default model", "", 200, true, "/v1/key"},
		{"default model, rejected key", "", 401, false, "/v1/key"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requests := fakeServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/v1/key" {
					w.WriteHeader(tt.keyStatus)
					_, _ = io.WriteString(w, `{"data":{"usage":0}}`)
					return
				}
				_, _ = io.WriteString(w, `{"data":[{"id":"`+listed+`"}]}`)
			})
			g, err := OpenRouter.New(llm.Config{APIKey: "sk-or-v1-fake", BaseURL: serverURL(t), Model: tt.model})
			if err != nil {
				t.Fatal(err)
			}
			st := g.Status(context.Background())
			wantModel := firstNonEmpty(tt.model, "openrouter/free")
			if st.Available != tt.want || st.Model != wantModel || !g.ValidModel(st.Model) {
				t.Errorf("status = %+v, want available %v with %s", st, tt.want, wantModel)
			}
			var paths []string
			for _, r := range requests() {
				paths = append(paths, r.path)
				if r.method != "GET" || r.header.Get("Authorization") != "Bearer sk-or-v1-fake" {
					t.Errorf("request = %+v", r)
				}
			}
			if got := strings.Join(paths, " "); got != tt.paths {
				t.Errorf("paths = %q, want %q", got, tt.paths)
			}
		})
	}
}

func TestOpenAIStatusRecipient(t *testing.T) {
	tests := []struct{ name, baseURL, want string }{
		{"OpenCode", OpenCodeBaseURL, "OpenCode"},
		{"OpenAI-compatible", OpenCodeBaseURL, "OpenCode"},
		{"OpenRouter", OpenRouterBaseURL, "OpenRouter"},
		{"OpenAI-compatible", OpenRouterBaseURL, "OpenRouter"},
		{"OpenRouter", "https://openrouter.ai.example/api/v1", "openrouter.ai.example"},
		{"OpenCode", "https://proxy.example/v1", "proxy.example"},
		{"OpenAI-compatible", "http://user:secret@localhost:11434/v1", "localhost:11434"},
	}
	for _, tt := range tests {
		// Without a key nothing is sent.
		if got := New(tt.name, tt.baseURL, "", "m").Status(context.Background()).Recipient; got != tt.want {
			t.Errorf("%s at %s: recipient = %q, want %q", tt.name, tt.baseURL, got, tt.want)
		}
	}
}

// serverURL is the base URL, with the version, of the last fakeServer.
func serverURL(t *testing.T) string {
	t.Helper()
	return lastServer.URL + "/v1"
}

var lastServer *httptest.Server

// fakeServer records what the server receives, like fakeAPI, without touching
// the environment of the Anthropic SDK.
func fakeServer(t *testing.T, handler http.HandlerFunc) (requests func() []request) {
	t.Helper()
	ch := make(chan request, 20)
	lastServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := request{method: r.Method, path: r.URL.Path, header: r.Header.Clone()}
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &got.body)
		ch <- got
		handler(w, r)
	}))
	t.Cleanup(lastServer.Close)
	return func() []request {
		var all []request
		for len(ch) > 0 {
			all = append(all, <-ch)
		}
		return all
	}
}
