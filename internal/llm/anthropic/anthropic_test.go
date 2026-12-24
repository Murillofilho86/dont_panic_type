package anthropic

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"dont-panic-type/internal/llm"
)

// TestMain cuts the tests off from the user's key, profile and base URL.
func TestMain(m *testing.M) {
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(name, "ANTHROPIC_") || strings.HasPrefix(name, "LLM_") {
			os.Unsetenv(name)
		}
	}
	home, err := os.MkdirTemp("", "dont-panic-type-home-*")
	if err != nil {
		log.Fatal(err)
	}
	os.Setenv("HOME", home)
	os.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	// Nothing listens here: a test without a fake cannot reach the real API.
	os.Setenv("ANTHROPIC_BASE_URL", "http://127.0.0.1:1")
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}

// request is what the fake API received.
type request struct {
	method, path string
	header       http.Header
	body         map[string]any
}

// fakeAPI serves handler as the Claude API and signs the client in with a key.
func fakeAPI(t *testing.T, handler http.HandlerFunc) (requests func() []request) {
	t.Helper()
	ch := make(chan request, 20)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := request{method: r.Method, path: r.URL.Path, header: r.Header.Clone()}
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &got.body)
		r.Body = io.NopCloser(strings.NewReader(string(b)))
		ch <- got
		handler(w, r)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ANTHROPIC_BASE_URL", srv.URL)
	t.Setenv("ANTHROPIC_API_KEY", "test-key")
	return func() []request {
		var all []request
		for len(ch) > 0 {
			all = append(all, <-ch)
		}
		return all
	}
}

// reply answers with status and body, and asks the SDK to retry without delay.
func reply(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Retry-After-Ms", "1")
		w.Header().Set("Request-Id", "req_test")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func message(stopReason, content string) http.HandlerFunc {
	return reply(200, `{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5",`+
		`"stop_reason":"`+stopReason+`","content":`+content+`,"usage":{"input_tokens":1,"output_tokens":1}}`)
}

// apiFailure answers with an error whose message quotes private text.
func apiFailure(status int, kind string) http.HandlerFunc {
	return reply(status, `{"type":"error","error":{"type":"`+kind+`","message":"bad input: PRIVATE-RESUME"}}`)
}

// hang answers only when the client gives up.
func hang(w http.ResponseWriter, r *http.Request) {
	_, _ = io.Copy(io.Discard, r.Body) // or the server cannot notice the client leaving
	select {
	case <-r.Context().Done():
	case <-time.After(5 * time.Second):
	}
}

var prompt = llm.Prompt{System: "Write a passage.", User: "<resume>\nPRIVATE-RESUME\n</resume>\n"}

const okContent = `[{"type":"text","text":"Practice text."}]`

func TestGenerateRequest(t *testing.T) {
	tests := []struct {
		name, flag, model, want string
		fallbacks               bool
	}{
		{"default", "", "", "claude-opus-5-5", true},
		{"flag", "claude-sonnet-4-6", "", "claude-sonnet-4-6", false},
		{"request over flag", "claude-sonnet-4-6", "claude-opus-5", "claude-opus-5", true},
		{"sonnet 5.5", "", "claude-sonnet-5-5", "claude-sonnet-5-5", true},
		{"fable", "", "claude-fable-5-2", "claude-fable-5-2", true},
		{"older opus", "", "claude-opus-4-8", "claude-opus-4-8", false},
		{"haiku", "", "claude-haiku-5-5", "claude-haiku-5-5", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requests := fakeAPI(t, message("end_turn", okContent))
			text, err := New(tt.flag).Generate(context.Background(), tt.model, prompt)
			if err != nil || text != "Practice text." {
				t.Fatalf("got %q, %v", text, err)
			}
			got := requests()
			if len(got) != 1 || got[0].method != "POST" || got[0].path != "/v1/messages" {
				t.Fatalf("requests = %v", got)
			}
			// API version 2026-10-21 sends the key as a bearer token.
			if got[0].header.Get("Authorization") != "Bearer test-key" {
				t.Error("the key from the environment was not used")
			}
			want := map[string]any{
				"model":      tt.want,
				"max_tokens": float64(16000),
				"system":     []any{map[string]any{"type": "text", "text": prompt.System}},
				"messages": []any{map[string]any{"role": "user",
					"content": []any{map[string]any{"type": "text", "text": prompt.User}}}},
			}
			beta := ""
			if tt.fallbacks {
				want["fallbacks"] = "default"
				beta = "server-side-fallback-2026-07-01"
			}
			// Nothing else: no tools, thinking, sampling parameters or streaming.
			if !reflect.DeepEqual(got[0].body, want) {
				t.Errorf("body = %#v, want %#v", got[0].body, want)
			}
			if h := got[0].header.Get("Anthropic-Beta"); h != beta {
				t.Errorf("anthropic-beta = %q, want %q", h, beta)
			}
		})
	}
}

func TestGenerateResponse(t *testing.T) {
	tests := []struct {
		name, stopReason, content, text, errorHas string
	}{
		{"text", "end_turn", okContent, "Practice text.", ""},
		{"other blocks skipped", "end_turn", `[{"type":"thinking","thinking":"hm","signature":"s"},
			{"type":"fallback","from":{"model":"claude-opus-5-5"},"to":{"model":"claude-opus-5"}},
			{"type":"text","text":"  One "},{"type":"text","text":"two.\n"}]`, "One two.", ""},
		{"refusal", "refusal", `[]`, "", "refused"},
		{"refusal with partial text", "refusal", okContent, "", "refused"},
		{"max tokens", "max_tokens", okContent, "", "cut off"},
		{"context window", "model_context_window_exceeded", okContent, "", "cut off"},
		{"empty", "end_turn", `[]`, "", "no text"},
		{"blank", "end_turn", `[{"type":"text","text":" \n"}]`, "", "no text"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeAPI(t, message(tt.stopReason, tt.content))
			text, err := New("").Generate(context.Background(), "", prompt)
			if text != tt.text || (err == nil) != (tt.errorHas == "") {
				t.Fatalf("got %q, %v", text, err)
			}
			if err != nil && (!strings.Contains(err.Error(), tt.errorHas) ||
				errors.Is(err, llm.ErrUnavailable) || errors.Is(err, llm.ErrTimeout)) {
				t.Errorf("error = %v", err)
			}
		})
	}
}

func TestGenerateAPIErrors(t *testing.T) {
	tests := []struct {
		status   int
		kind     string
		is       error // nil means a plain failure
		attempts int   // the SDK retries some of them
	}{
		{400, "invalid_request_error", nil, 1},
		{401, "authentication_error", llm.ErrUnavailable, 1},
		{402, "billing_error", nil, 1},
		{403, "permission_error", llm.ErrUnavailable, 1},
		{404, "not_found_error", nil, 1},
		{429, "rate_limit_error", nil, 3},
		{500, "api_error", nil, 3},
		{504, "timeout_error", llm.ErrTimeout, 3},
		{529, "overloaded_error", nil, 3},
	}
	for _, tt := range tests {
		t.Run(tt.kind, func(t *testing.T) {
			requests := fakeAPI(t, apiFailure(tt.status, tt.kind))
			_, err := New("").Generate(context.Background(), "", prompt)
			if err == nil {
				t.Fatal("no error")
			}
			if errors.Is(err, llm.ErrUnavailable) != (tt.is == llm.ErrUnavailable) || errors.Is(err, llm.ErrTimeout) != (tt.is == llm.ErrTimeout) {
				t.Errorf("error = %v, want %v", err, tt.is)
			}
			for _, want := range []string{tt.kind, "req_test"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q lacks %q", err, want)
				}
			}
			if strings.Contains(err.Error(), "PRIVATE") {
				t.Errorf("error quotes the request: %v", err)
			}
			if n := len(requests()); n != tt.attempts {
				t.Errorf("%d requests, want %d", n, tt.attempts)
			}
		})
	}
}

func TestGenerateTimeout(t *testing.T) {
	fakeAPI(t, hang)
	a := New("")
	a.Timeout = 50 * time.Millisecond
	if _, err := a.Generate(context.Background(), "", prompt); !errors.Is(err, llm.ErrTimeout) {
		t.Errorf("error = %v", err)
	}
}

func TestGenerateCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var stopped atomic.Bool
	done := make(chan struct{})
	fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		defer close(done)
		cancel() // the browser leaves while the model is writing
		hang(w, r)
		stopped.Store(r.Context().Err() != nil)
	})
	if _, err := New("").Generate(ctx, "", prompt); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v", err)
	}
	<-done
	if !stopped.Load() {
		t.Error("the request to the API was not canceled")
	}
}

func TestGenerateBadAnswer(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		baseURL string // replaces the fake if set
		want    string
	}{
		{"not JSON", reply(200, `{"PRIVATE`), "", "cannot read the answer"},
		{"unreachable", nil, "http://127.0.0.1:1", "cannot reach"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeAPI(t, tt.handler)
			if tt.baseURL != "" {
				t.Setenv("ANTHROPIC_BASE_URL", tt.baseURL)
			}
			_, err := New("").Generate(context.Background(), "", prompt)
			if err == nil || !strings.Contains(err.Error(), tt.want) || strings.Contains(err.Error(), "PRIVATE") {
				t.Errorf("error = %v, want %q", err, tt.want)
			}
		})
	}
}

// profile writes what "ant auth login" leaves on disk.
func profile(t *testing.T, token string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("ANTHROPIC_CONFIG_DIR", dir)
	expires := time.Now().Add(time.Hour).Unix()
	credentials, err := json.Marshal(map[string]any{
		"version": "1.0", "type": "oauth_token", "access_token": token, "refresh_token": "r", "expires_at": expires})
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"configs/default.json":     `{"version":"1.0","authentication":{"type":"user_oauth","client_id":"test"}}`,
		"credentials/default.json": string(credentials),
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCredentials(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T)
		auth  string // Authorization header; empty means nothing may be sent
	}{
		{"profile of ant auth login", func(t *testing.T) { profile(t, "oauth-token") }, "Bearer oauth-token"},
		{"auth token", func(t *testing.T) { t.Setenv("ANTHROPIC_AUTH_TOKEN", "env-token") }, "Bearer env-token"},
		{"none", func(*testing.T) {}, ""},
		{"missing profile", func(t *testing.T) { t.Setenv("ANTHROPIC_PROFILE", "nobody") }, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requests := fakeAPI(t, message("end_turn", okContent))
			t.Setenv("ANTHROPIC_API_KEY", "")
			tt.setup(t)
			a := New("")
			text, err := a.Generate(context.Background(), "", prompt)
			available := a.Status(context.Background()).Available
			got := requests()
			if tt.auth == "" {
				if !errors.Is(err, llm.ErrUnavailable) || available || len(got) != 0 {
					t.Errorf("error = %v, available = %v, %d requests", err, available, len(got))
				}
				return
			}
			if err != nil || text == "" || len(got) != 2 {
				t.Fatalf("got %q, %v, %d requests", text, err, len(got))
			}
			for _, r := range got {
				if r.header.Get("Authorization") != tt.auth {
					t.Errorf("Authorization = %q", r.header.Get("Authorization"))
				}
			}
		})
	}
}

func TestStatus(t *testing.T) {
	model := `{"id":"claude-opus-5-5","type":"model","display_name":"Claude","created_at":"2026-01-01T00:00:00Z"}`
	tests := []struct {
		name, flag, want string
		handler          http.HandlerFunc
		available        bool
	}{
		{"available", "", "claude-opus-5-5", reply(200, model), true},
		{"model from the flag", "claude-haiku-5-5", "claude-haiku-5-5", reply(200, model), true},
		{"rejected key", "", "claude-opus-5-5", apiFailure(401, "authentication_error"), false},
		{"unknown model", "claude-nope", "claude-nope", apiFailure(404, "not_found_error"), false},
		{"API down", "", "claude-opus-5-5", apiFailure(500, "api_error"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requests := fakeAPI(t, tt.handler)
			got := New(tt.flag).Status(context.Background())
			// The fake API is not the address of Anthropic, so its host is named.
			host := strings.TrimPrefix(os.Getenv("ANTHROPIC_BASE_URL"), "http://")
			if want := (llm.Status{Available: tt.available, Model: tt.want, Recipient: host}); got != want {
				t.Errorf("status = %v, want %v", got, want)
			}
			// One free call, without retries.
			r := requests()
			if len(r) != 1 || r[0].method != "GET" || r[0].path != "/v1/models/"+tt.want {
				t.Errorf("requests = %v", r)
			}
		})
	}
}

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestStatusRecipient(t *testing.T) {
	// Nothing leaves the computer: the transport refuses every request.
	offline := option.WithHTTPClient(&http.Client{Transport: transport(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("offline")
	})})
	tests := []struct{ name, key, baseURL, want string }{
		{"own address", "test-key", "https://api.anthropic.com", "Anthropic"},
		{"another address", "test-key", "https://proxy.example/claude", "proxy.example"},
		{"another address, no credentials", "", "https://proxy.example", "proxy.example"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ANTHROPIC_API_KEY", tt.key)
			t.Setenv("ANTHROPIC_BASE_URL", tt.baseURL)
			if got := New("", offline).Status(context.Background()).Recipient; got != tt.want {
				t.Errorf("recipient = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStatusGivesUp(t *testing.T) {
	fakeAPI(t, hang)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if got := New("").Status(ctx); got.Available {
		t.Errorf("status = %v", got)
	}
}

func TestValidModel(t *testing.T) {
	tests := []struct {
		model string
		ok    bool
	}{
		{"claude-opus-5-5", true},
		{"claude-haiku-4-5-20251001", true},
		{"", false},
		{"claude-", false},
		{"gpt-4", false},
		{"anthropic/claude-opus-5-5", false},
		{"claude-opus/../../files", false},
		{"claude-opus 5", false},
		{"--claude-x", false},
		{"claude-" + strings.Repeat("a", 81), false},
	}
	for _, tt := range tests {
		if ValidModel(tt.model) != tt.ok {
			t.Errorf("ValidModel(%q) = %v", tt.model, !tt.ok)
		}
	}
}
