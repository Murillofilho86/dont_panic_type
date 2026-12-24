// Package openaicompat is the adapter of every API that speaks the OpenAI chat
// completions protocol: OpenCode Zen, OpenRouter, OpenAI, local servers. It
// implements llm.Generator.
package openaicompat

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"dont-panic-type/internal/llm"
)

// OpenAICompat calls any API that speaks the OpenAI chat completions protocol:
// OpenCode Zen, OpenRouter, OpenAI itself, or a local server. Errors never carry
// the text of a request or of a response.
type OpenAICompat struct {
	Name         string        // shown in errors, such as "OpenCode"
	BaseURL      string        // up to and including the version, such as https://opencode.ai/zen/v1
	APIKey       string        // sent as a bearer token
	Model        string        // default model
	Timeout      time.Duration // of one generation; zero means 3 minutes
	HTTPClient   *http.Client  // nil means a client without a timeout of its own
	errNoKeyHint error
}

const (
	maxTokens      = 16000
	defaultTimeout = 3 * time.Minute
	statusTimeout  = 10 * time.Second
)

// compatModelPattern accepts ids such as "kimi-k2", "gpt-5", "qwen/qwen3:free".
// The id only travels in a JSON body, but it may not look like a flag or a path.
var compatModelPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/-]{0,99}$`)

// New returns a client for baseURL. The key is sent only to baseURL.
func New(name, baseURL, apiKey, model string) *OpenAICompat {
	return &OpenAICompat{
		Name: name, BaseURL: strings.TrimRight(baseURL, "/"), APIKey: apiKey, Model: model,
		errNoKeyHint: fmt.Errorf("%w: set LLM_API_KEY (the key of %s), then restart the app",
			llm.ErrUnavailable, name),
	}
}

// ValidModel reports whether model is a plausible id for this API.
func (*OpenAICompat) ValidModel(model string) bool {
	return compatModelPattern.MatchString(model) && !strings.Contains(model, "..")
}

func (o *OpenAICompat) client() *http.Client {
	if o.HTTPClient != nil {
		return o.HTTPClient
	}
	return http.DefaultClient
}

// recipient names who gets the requests: OpenCode at its own address, and the
// host at any other.
func (o *OpenAICompat) recipient() string {
	u, err := url.Parse(o.BaseURL)
	switch {
	case err != nil || u.Host == "":
		return o.Name
	case u.Host == openCodeHost:
		return "OpenCode"
	}
	return u.Host
}

// Status reports whether the key is accepted and the default model is listed.
// Listing models is free.
func (o *OpenAICompat) Status(ctx context.Context) llm.Status {
	st := llm.Status{Model: o.Model, Recipient: o.recipient()}
	if o.APIKey == "" {
		return st
	}
	ctx, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()
	req, err := o.request(ctx, http.MethodGet, "/models", nil)
	if err != nil {
		return st
	}
	resp, err := o.client().Do(req)
	if err != nil {
		return st
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return st
	}
	var list struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&list); err != nil {
		return st
	}
	// An empty or unreadable list is not a reason to refuse: some servers omit it.
	if len(list.Data) == 0 {
		st.Available = true
		return st
	}
	for _, m := range list.Data {
		if m.ID == o.Model {
			st.Available = true
			break
		}
	}
	return st
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model     string        `json:"model"`
	Messages  []chatMessage `json:"messages"`
	MaxTokens int           `json:"max_tokens"`
}

type chatResponse struct {
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Content string `json:"content"`
			Refusal string `json:"refusal"`
		} `json:"message"`
	} `json:"choices"`
}

// Generate sends one request, without tools, and returns the text of the answer.
func (o *OpenAICompat) Generate(ctx context.Context, model string, prompt llm.Prompt) (string, error) {
	if model == "" {
		model = o.Model
	}
	if !o.ValidModel(model) {
		return "", errors.New("model is not a valid id for " + o.Name)
	}
	if o.APIKey == "" {
		return "", o.errNoKeyHint
	}
	timeout := o.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	body, err := json.Marshal(chatRequest{
		Model:     model,
		MaxTokens: maxTokens,
		Messages: []chatMessage{
			{Role: "system", Content: prompt.System},
			{Role: "user", Content: prompt.User},
		},
	})
	if err != nil {
		return "", errors.New("cannot build the request")
	}
	req, err := o.request(ctx, http.MethodPost, "/chat/completions", body)
	if err != nil {
		return "", errors.New("cannot build the request")
	}
	resp, err := o.client().Do(req)
	if err != nil {
		return "", o.transportError(ctx, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// The body is dropped: providers may quote the request in it.
		detail := fmt.Sprintf("the %s API returned %d", o.Name, resp.StatusCode)
		switch resp.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return "", fmt.Errorf("%w; %s", o.errNoKeyHint, detail)
		case http.StatusGatewayTimeout, http.StatusRequestTimeout:
			return "", fmt.Errorf("%w; %s", llm.ErrTimeout, detail)
		}
		return "", errors.New(detail)
	}

	var out chatResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 16<<20)).Decode(&out); err != nil {
		if ctx.Err() != nil {
			return "", o.transportError(ctx, err)
		}
		return "", errors.New("cannot read the answer of the " + o.Name + " API")
	}
	if len(out.Choices) == 0 {
		return "", errors.New("the model returned no text")
	}
	choice := out.Choices[0]
	// The finish reason comes first: a refused or cut answer is not a practice text.
	switch {
	case choice.FinishReason == "content_filter" || choice.Message.Refusal != "":
		return "", errors.New("the model refused to write this text")
	case choice.FinishReason == "length":
		return "", errors.New("the answer was cut off before it was complete")
	}
	if s := strings.TrimSpace(choice.Message.Content); s != "" {
		return s, nil
	}
	return "", errors.New("the model returned no text")
}

func (o *OpenAICompat) request(ctx context.Context, method, path string, body []byte) (*http.Request, error) {
	var r io.Reader
	if body != nil {
		r = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, o.BaseURL+path, r)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+o.APIKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

// transportError explains a request that did not complete. The error of net/http
// is left out because it quotes the URL.
func (o *OpenAICompat) transportError(ctx context.Context, err error) error {
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return llm.ErrTimeout
	case ctx.Err() != nil:
		return ctx.Err()
	}
	var netErr *url.Error
	if errors.As(err, &netErr) {
		return errors.New("cannot reach the " + o.Name + " API")
	}
	return errors.New("cannot read the answer of the " + o.Name + " API")
}

var _ llm.Generator = (*OpenAICompat)(nil)

const (
	// OpenCodeBaseURL is the OpenAI-compatible endpoint of OpenCode Zen.
	OpenCodeBaseURL = "https://" + openCodeHost + "/zen/v1"
	openCodeHost    = "opencode.ai"
	// DefaultOpenCodeModel is used with OpenCode when no model is configured.
	// Zen changes its catalogue: set LLM_MODEL if this one is gone.
	DefaultOpenCodeModel = "kimi-k2"
)

// OpenCode registers OpenCode Zen. It takes any key that no other provider
// claims, so a new token is all that is needed to use it.
var OpenCode = llm.Provider{
	Name:   "opencode",
	KeyEnv: []string{"OPENCODE_API_KEY"},
	New: func(cfg llm.Config) (llm.Generator, error) {
		return New("OpenCode", firstNonEmpty(cfg.BaseURL, OpenCodeBaseURL),
			cfg.APIKey, firstNonEmpty(cfg.Model, DefaultOpenCodeModel)), nil
	},
}

// Custom registers any other OpenAI-compatible API. It never claims a key: it
// is chosen with LLM_PROVIDER=openai, and needs LLM_BASE_URL and LLM_MODEL.
var Custom = llm.Provider{
	Name:    "openai",
	OwnsKey: func(string) bool { return false },
	New: func(cfg llm.Config) (llm.Generator, error) {
		if cfg.BaseURL == "" {
			return nil, errors.New(`LLM_BASE_URL is required for provider "openai"`)
		}
		if cfg.Model == "" {
			return nil, errors.New(`LLM_MODEL is required for provider "openai"`)
		}
		return New("OpenAI-compatible", cfg.BaseURL, cfg.APIKey, cfg.Model), nil
	},
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
