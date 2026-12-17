package llm

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

const (
	// DefaultModel is used when neither the flag nor the request names one.
	DefaultModel = "claude-opus-5-5"

	maxTokens      = 16000
	defaultTimeout = 3 * time.Minute
	statusTimeout  = 10 * time.Second
)

var modelPattern = regexp.MustCompile(`^claude-[a-z0-9-]{1,80}$`)

// fallbackModels accept fallbacks "default": the API then retries a refused
// request on another model. Other models reject the parameter or ignore it.
var fallbackModels = map[string]bool{
	"claude-fable-5-1":  true,
	"claude-fable-5-2":  true,
	"claude-opus-5":     true,
	"claude-opus-5-5":   true,
	"claude-sonnet-5-5": true,
}

// ValidModel reports whether model looks like a Claude model id.
func ValidModel(model string) bool {
	return modelPattern.MatchString(model)
}

// Anthropic calls the Claude API. Errors never carry the text of a request or of
// a response.
type Anthropic struct {
	Model   string        // default model; empty means DefaultModel
	Timeout time.Duration // of one generation; zero means 3 minutes
	client  anthropic.Client
}

// NewAnthropic reads credentials the way the SDK does: ANTHROPIC_API_KEY,
// ANTHROPIC_AUTH_TOKEN or an "ant auth login" profile. ANTHROPIC_BASE_URL is
// honoured. The app itself never handles a key.
func NewAnthropic(model string) *Anthropic {
	return &Anthropic{Model: model, client: anthropic.NewClient()}
}

func (a *Anthropic) defaultModel() string {
	if a.Model == "" {
		return DefaultModel
	}
	return a.Model
}

// Status reports whether the default model can be reached with the credentials
// found. Retrieving a model is free.
func (a *Anthropic) Status(ctx context.Context) Status {
	ctx, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()
	var signedIn bool
	model := a.defaultModel()
	_, err := a.client.Models.Get(ctx, model, anthropic.ModelGetParams{},
		option.WithMaxRetries(0), requireCredentials(&signedIn))
	return Status{Available: err == nil, Model: model}
}

// Generate sends one request, without tools, and returns the text of the answer.
func (a *Anthropic) Generate(ctx context.Context, model string, prompt Prompt) (string, error) {
	if model == "" {
		model = a.defaultModel()
	}
	if !ValidModel(model) {
		return "", errors.New("model must be a Claude model id")
	}
	timeout := a.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	params := anthropic.BetaMessageNewParams{
		Model:     model,
		MaxTokens: maxTokens,
		System:    []anthropic.BetaTextBlockParam{{Text: prompt.System}},
		Messages: []anthropic.BetaMessageParam{
			anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(prompt.User)),
		},
	}
	if fallbackModels[model] {
		params.Betas = []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01}
		params.Fallbacks = anthropic.BetaFallbacksParamOfDefault()
	}

	var signedIn bool
	msg, err := a.client.Beta.Messages.New(ctx, params, requireCredentials(&signedIn))
	if err != nil {
		return "", requestError(ctx, err, signedIn)
	}

	// The stop reason comes first: a refused or cut answer is not a practice text.
	switch msg.StopReason {
	case anthropic.BetaStopReasonRefusal:
		return "", errors.New("the model refused to write this text")
	case anthropic.BetaStopReasonMaxTokens, anthropic.BetaStopReasonModelContextWindowExceeded:
		return "", errors.New("the answer was cut off before it was complete")
	}
	var text strings.Builder
	for _, block := range msg.Content {
		if block.Type == "text" {
			text.WriteString(block.Text)
		}
	}
	if s := strings.TrimSpace(text.String()); s != "" {
		return s, nil
	}
	return "", errors.New("the model returned no text")
}

// requireCredentials stops a request that has no credential before anything is
// sent. It runs after the SDK has added one, and records that it did: an error
// without it comes from looking the credentials up.
func requireCredentials(signedIn *bool) option.RequestOption {
	return option.WithMiddleware(func(r *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		if r.Header.Get("X-Api-Key") == "" && r.Header.Get("Authorization") == "" {
			return nil, ErrUnavailable
		}
		*signedIn = true
		return next(r)
	})
}

// requestError explains why a request failed. The messages of the API and of the
// SDK are left out, because they may quote the request.
func requestError(ctx context.Context, err error, signedIn bool) error {
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return ErrTimeout
	case ctx.Err() != nil:
		return ctx.Err()
	}
	var apiErr *anthropic.Error
	if errors.As(err, &apiErr) {
		detail := fmt.Sprintf("the Anthropic API returned %d %s", apiErr.StatusCode, apiErr.Type())
		if apiErr.RequestID != "" {
			detail += " (request " + apiErr.RequestID + ")"
		}
		switch apiErr.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return fmt.Errorf("%w; %s", ErrUnavailable, detail)
		case http.StatusGatewayTimeout:
			return fmt.Errorf("%w; %s", ErrTimeout, detail)
		}
		return errors.New(detail)
	}
	var netErr *url.Error
	if errors.As(err, &netErr) {
		return errors.New("cannot reach the Anthropic API")
	}
	if !signedIn {
		return ErrUnavailable
	}
	return errors.New("cannot read the answer of the Anthropic API")
}
