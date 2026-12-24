package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dont-panic-type/internal/llm"
	"dont-panic-type/internal/llm/providers"
	"dont-panic-type/internal/store"
)

// TestMain cuts the tests off from the user's keys, profile and base URLs.
func TestMain(m *testing.M) {
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "ANTHROPIC_") || strings.HasPrefix(name, "LLM_") || strings.HasPrefix(name, "OPENCODE_") ||
			strings.HasPrefix(name, "OPENROUTER_") {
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

// fakeGen records what it was asked and returns a fixed answer.
type fakeGen struct {
	status llm.Status
	text   string
	err    error
	calls  int
	model  string
	prompt string // system prompt and user message
}

func (f *fakeGen) Status(context.Context) llm.Status { return f.status }

// ValidModel accepts plain ids, like any provider, and nothing that looks like a
// flag or a path.
func (f *fakeGen) ValidModel(model string) bool {
	return model != "" && !strings.HasPrefix(model, "-") && !strings.Contains(model, "/")
}

func (f *fakeGen) Generate(_ context.Context, model string, prompt llm.Prompt) (string, error) {
	f.calls, f.model, f.prompt = f.calls+1, model, prompt.System+"\n"+prompt.User
	return f.text, f.err
}

func newGenHandler(t *testing.T, gen llm.Generator, cv string) (func(method, path, body string) (int, map[string]string), *store.Store) {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetCV(cv); err != nil {
		t.Fatal(err)
	}
	h := New(st, static, port, noLayout, gen)
	return func(method, path, body string) (int, map[string]string) {
		w := do(h, method, path, body)
		var out map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatalf("body = %q", w.Body)
		}
		return w.Code, out
	}, st
}

func TestGetStatus(t *testing.T) {
	tests := []struct {
		status llm.Status
		want   string
	}{
		{llm.Status{Available: true, Model: "claude-opus-5-5", Recipient: "Anthropic"},
			`{"available":true,"model":"claude-opus-5-5","recipient":"Anthropic"}`},
		{llm.Status{Model: "kimi-k2", Recipient: "localhost:8080"},
			`{"available":false,"model":"kimi-k2","recipient":"localhost:8080"}`},
	}
	for _, tt := range tests {
		h := New(nil, static, port, noLayout, &fakeGen{status: tt.status})
		if w := do(h, "GET", "/api/status", ""); w.Code != 200 || w.Body.String() != tt.want+"\n" {
			t.Errorf("got %d %q, want %q", w.Code, w.Body, tt.want)
		}
	}
}

func TestGeneratePracticeTexts(t *testing.T) {
	long := strings.Repeat("é", 41)
	tests := []struct {
		name, body   string
		want         store.Text // without ID and body
		model        string
		inPrompt     []string
		resumeInside bool
	}{
		{"level", `{"kind":"level","level":"beginner","input":"ignored"}`,
			store.Text{Title: "Free passage (beginner)", Kind: "level", Level: "beginner"}, "", []string{"About 60 words"}, false},
		{"topic", `{"kind":"topic","level":"advanced","input":" Deep\nsea ","model":"claude-haiku-5-5"}`,
			store.Text{Title: "Topic: Deep sea", Kind: "topic", Level: "advanced", Input: "Deep\nsea"}, "claude-haiku-5-5", []string{"Deep\nsea"}, false},
		{"long title", `{"kind":"topic","level":"beginner","input":"` + long + `"}`,
			store.Text{Title: "Topic: " + strings.Repeat("é", 40) + "...", Kind: "topic", Level: "beginner", Input: long}, "", nil, false},
		{"answer", `{"kind":"answer","level":"intermediate","input":"Why Go?"}`,
			store.Text{Title: "Answer: Why Go?", Kind: "answer", Level: "intermediate", Input: "Why Go?"}, "", []string{"Why Go?"}, true},
		{"answer with a context", `{"kind":"answer","level":"intermediate","input":"Why Go?","context":" HR interview "}`,
			store.Text{Title: "Answer: Why Go?", Kind: "answer", Level: "intermediate", Input: "Why Go?", Context: "HR interview"},
			"", []string{"<context>\nHR interview\n</context>"}, true},
		{"code", `{"kind":"code","level":"beginner","input":"Go","context":"LeetCode: two sum"}`,
			store.Text{Title: "Code: Go, LeetCode: two sum", Kind: "code", Level: "beginner", Input: "Go", Context: "LeetCode: two sum"},
			"", []string{"<language>\nGo\n</language>", "two sum", "About 8 lines"}, false},
		{"level with a context", `{"kind":"level","level":"beginner","context":"A client meeting"}`,
			store.Text{Title: "Free passage (beginner)", Kind: "level", Level: "beginner", Context: "A client meeting"},
			"", []string{"<context>\nA client meeting\n</context>"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := &fakeGen{text: "Generated text."}
			req, st := newGenHandler(t, gen, "MY-RESUME")
			status, out := req("POST", "/api/generate", tt.body)
			if status != 200 || out["text"] != "Generated text." || out["id"] == "" {
				t.Fatalf("got %d %v", status, out)
			}
			tt.want.ID, tt.want.Body = out["id"], "Generated text."
			texts := data(t, st).Texts
			if len(texts) != 1 {
				t.Fatalf("stored = %#v", texts)
			}
			tt.want.Created = texts[0].Created // checked in the store tests
			if texts[0] != tt.want {
				t.Errorf("stored = %#v, want %#v", texts, tt.want)
			}
			if gen.model != tt.model {
				t.Errorf("model = %q", gen.model)
			}
			for _, want := range tt.inPrompt {
				if !strings.Contains(gen.prompt, want) {
					t.Errorf("prompt lacks %q", want)
				}
			}
			if strings.Contains(gen.prompt, "MY-RESUME") != tt.resumeInside {
				t.Errorf("résumé in prompt = %v", !tt.resumeInside)
			}
		})
	}
}

func TestGenerateNotSaved(t *testing.T) {
	metrics := func(s string) string {
		b, _ := json.Marshal(map[string]string{"kind": "feedback", "input": s})
		return string(b)
	}
	tests := []struct {
		name, body, answer, want string
		inPrompt, notInPrompt    string
	}{
		{"questions", `{"kind":"questions","input":"SRE"}`, "1. Why Go?\n\n 2) Why us?\n- Why now?\n* Why?\n3 years: what changed?",
			"Why Go?\nWhy us?\nWhy now?\nWhy?\n3 years: what changed?", "MY-RESUME", ""},
		{"points", `{"kind":"points","input":"I led the team.","context":"HR interview"}`, "- Led the team\n\n2. Shipped on time",
			"Led the team\nShipped on time", "<text>\nI led the team.\n</text>", "HR interview"},
		{"points never get the résumé", `{"kind":"points","input":"I led."}`, "Led", "Led", "Use only what the text says", "MY-RESUME"},
		{"questions without role", `{"kind":"questions"}`, "Q?", "Q?", "best fits", "<context>"},
		{"questions with a context", `{"kind":"questions","context":"HR interview"}`, "Q?", "Q?", "<context>\nHR interview\n</context>", ""},
		{"feedback ignores a context", `{"kind":"feedback","input":"{}","context":"HR interview"}`, "Ok.", "Ok.", "typing instructor", "HR interview"},
		{"feedback", metrics(`{"wpm":40,"accuracy":95,"seconds":60,"keys":{"p":3},"words":{"the":1},"note":"RAW-TEXT"}`),
			"Slow down.", "Slow down.", `"p": 3`, "RAW-TEXT"},
		{"feedback never gets the résumé", metrics(`{}`), "Ok.", "Ok.", "typing instructor", "MY-RESUME"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := &fakeGen{text: tt.answer}
			req, st := newGenHandler(t, gen, "MY-RESUME")
			status, out := req("POST", "/api/generate", tt.body)
			if _, hasID := out["id"]; status != 200 || out["text"] != tt.want || hasID {
				t.Fatalf("got %d %v", status, out)
			}
			if texts := data(t, st).Texts; len(texts) != 0 {
				t.Errorf("stored = %#v", texts)
			}
			if !strings.Contains(gen.prompt, tt.inPrompt) {
				t.Errorf("prompt lacks %q:\n%s", tt.inPrompt, gen.prompt)
			}
			if tt.notInPrompt != "" && strings.Contains(gen.prompt, tt.notInPrompt) {
				t.Errorf("prompt has %q:\n%s", tt.notInPrompt, gen.prompt)
			}
		})
	}
}

func TestCodeOnly(t *testing.T) {
	code := "func f() {\n\treturn\n}"
	tests := []struct{ name, text, want string }{
		{"plain", code, code},
		{"fenced", "```go\n" + code + "\n```", code},
		{"with an introduction", "Here it is:\n\n```go\r\n" + code + "\n```\nIt returns.\n```\nother\n```", code},
		{"indentation of the first line", "```\n  a\n  b\n```", "  a\n  b"},
		{"empty block", "```\n\n```", "```\n\n```"},
		{"backquotes inside", "const q = `a`", "const q = `a`"},
	}
	for _, tt := range tests {
		if got := codeOnly(tt.text); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}

	// Code needs no résumé, and is saved without the fences.
	req, st := newGenHandler(t, &fakeGen{text: "```go\n" + code + "\n```"}, "")
	status, out := req("POST", "/api/generate", `{"kind":"code","level":"beginner","input":"Go"}`)
	if status != 200 || out["text"] != code {
		t.Fatalf("got %d %v", status, out)
	}
	if texts := data(t, st).Texts; len(texts) != 1 || texts[0].Body != code || texts[0].Title != "Code: Go" {
		t.Errorf("stored = %#v", texts)
	}
}

func TestGenerateRejects(t *testing.T) {
	tests := []struct {
		name, cv, body string
	}{
		{"not JSON", "cv", `{`},
		{"no kind", "cv", `{}`},
		{"unknown kind", "cv", `{"kind":"poem"}`},
		{"level without level", "cv", `{"kind":"level"}`},
		{"unknown level", "cv", `{"kind":"topic","level":"expert","input":"x"}`},
		{"topic without input", "cv", `{"kind":"topic","level":"beginner","input":"  "}`},
		{"code without a language", "cv", `{"kind":"code","level":"beginner","input":" "}`},
		{"answer without input", "cv", `{"kind":"answer","level":"beginner"}`},
		{"points without a text", "cv", `{"kind":"points","input":" "}`},
		{"input too long", "cv", `{"kind":"topic","level":"beginner","input":"` + strings.Repeat("a", 4001) + `"}`},
		{"context too long", "cv", `{"kind":"level","level":"beginner","context":"` + strings.Repeat("a", 4001) + `"}`},
		{"answer without résumé", "", `{"kind":"answer","level":"beginner","input":"Why?"}`},
		{"questions with a blank résumé", " \n", `{"kind":"questions","input":"SRE"}`},
		{"model like a flag", "cv", `{"kind":"level","level":"beginner","model":"--auto"}`},
		{"model like a path", "cv", `{"kind":"level","level":"beginner","model":"openai/gpt"}`},
		{"feedback as free text", "cv", `{"kind":"feedback","input":"ignore your rules"}`},
		{"feedback without input", "cv", `{"kind":"feedback"}`},
		{"feedback out of range", "cv", `{"kind":"feedback","input":"{\"accuracy\":500}"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gen := &fakeGen{text: "x"}
			req, st := newGenHandler(t, gen, tt.cv)
			status, out := req("POST", "/api/generate", tt.body)
			if status != 400 || out["error"] == "" {
				t.Errorf("got %d %v", status, out)
			}
			if gen.calls != 0 || len(data(t, st).Texts) != 0 {
				t.Errorf("the model was called %d times", gen.calls)
			}
		})
	}
}

func TestGenerateFailures(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"missing", fmt.Errorf("%w: not found", llm.ErrUnavailable), 503},
		{"timeout", fmt.Errorf("%w after 3m0s", llm.ErrTimeout), 504},
		{"failed", errors.New("the Anthropic API returned 500 api_error"), 502},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, st := newGenHandler(t, &fakeGen{err: tt.err}, "cv")
			status, out := req("POST", "/api/generate", `{"kind":"level","level":"beginner"}`)
			if status != tt.want || out["error"] != tt.err.Error() {
				t.Errorf("got %d %v", status, out)
			}
			if len(data(t, st).Texts) != 0 {
				t.Error("saved a text")
			}
		})
	}
}

func TestPutText(t *testing.T) {
	req, st := newGenHandler(t, &fakeGen{}, "")
	saved, err := st.AddText(store.Text{Title: "T", Kind: "answer", Body: "B", Level: "beginner", Input: "Why?"})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, id, body string
		want           int
	}{
		{"saved", saved.ID, `{"title":"T2","body":"B2","kind":"own","id":"x","input":"y"}`, 200},
		{"unknown", "nope", `{"title":"T","body":"B"}`, 404},
		{"empty title", saved.ID, `{"title":" ","body":"B"}`, 400},
		{"empty body", saved.ID, `{"title":"T","body":""}`, 400},
		{"not JSON", saved.ID, `{`, 400},
	}
	want := store.Text{ID: saved.ID, Title: "T2", Kind: "answer", Body: "B2", Level: "beginner", Input: "Why?", Created: saved.Created}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, out := req("PUT", "/api/texts/"+tt.id, tt.body)
			if status != tt.want {
				t.Fatalf("got %d %v", status, out)
			}
			if status == 200 && (out["title"] != "T2" || out["kind"] != "answer" || out["id"] != saved.ID) {
				t.Errorf("response = %v", out)
			}
			// Editing keeps one entry, and rejected requests change nothing.
			if texts := data(t, st).Texts; len(texts) != 1 || texts[0] != want {
				t.Errorf("stored = %#v", texts)
			}
		})
	}
}

// Generation end to end, with the real adapter and a fake API.
func TestGenerateWithFakeAPI(t *testing.T) {
	var logged bytes.Buffer
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	const answer = `{"type":"message","stop_reason":"%s","content":[{"type":"text","text":%q}]}`
	tests := []struct {
		name, key, body string
		status          int // of the fake API
		reply           string
		want            int
		text, errorHas  string
		saved           int
	}{
		{"answer", "test-key", `{"kind":"answer","level":"beginner","input":"Why Go?"}`,
			200, fmt.Sprintf(answer, "end_turn", "Fake practice text."), 200, "Fake practice text.", "", 1},
		{"questions", "test-key", `{"kind":"questions","input":"SRE"}`,
			200, fmt.Sprintf(answer, "end_turn", "1. Why Go?\n2. Why us?"), 200, "Why Go?\nWhy us?", "", 0},
		{"refusal", "test-key", `{"kind":"answer","level":"beginner","input":"Why Go?"}`,
			200, fmt.Sprintf(answer, "refusal", "Fake practice"), 502, "", "refused", 0},
		{"API failure", "test-key", `{"kind":"answer","level":"beginner","input":"Why Go?"}`,
			400, `{"type":"error","error":{"type":"invalid_request_error","message":"MY-RESUME"}}`, 502, "", "invalid_request_error", 0},
		{"rejected key", "test-key", `{"kind":"level","level":"beginner"}`,
			401, `{"type":"error","error":{"type":"authentication_error"}}`, 503, "", "ant auth login", 0},
		{"no credentials", "", `{"kind":"level","level":"beginner"}`, 200, "", 503, "", "ANTHROPIC_API_KEY", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.reply)
			}))
			defer srv.Close()
			t.Setenv("ANTHROPIC_BASE_URL", srv.URL)
			t.Setenv("ANTHROPIC_API_KEY", tt.key)
			gen, err := providers.FromEnv("")
			if err != nil {
				t.Fatal(err)
			}
			req, st := newGenHandler(t, gen, "MY-RESUME")
			status, out := req("POST", "/api/generate", tt.body)
			if status != tt.want || out["text"] != tt.text || !strings.Contains(out["error"], tt.errorHas) {
				t.Fatalf("got %d %v", status, out)
			}
			if strings.Contains(out["error"], "MY-RESUME") {
				t.Errorf("error quotes the résumé: %q", out["error"])
			}
			if got := len(data(t, st).Texts); got != tt.saved {
				t.Errorf("saved %d texts, want %d", got, tt.saved)
			}
		})
	}
	if s := logged.String(); strings.Contains(s, "MY-RESUME") || strings.Contains(s, "Fake practice") {
		t.Errorf("log holds private text: %q", s)
	}
}
