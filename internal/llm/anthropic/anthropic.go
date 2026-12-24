// Package anthropic is the adapter of the Claude API: it implements llm.Generator.
// Nothing outside this package, and outside providers, knows about Claude.
package anthropic

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	sdk "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"dont-panic-type/internal/llm"
)

const (
	// DefaultModel is used when neither the flag nor the request names one.
	DefaultModel = "claude-opus-5-5"

	maxTokens      = 16000
	defaultTimeout = 3 * time.Minute
	statusTimeout  = 10 * time.Second
	ownHost        = "api.anthropic.com"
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
	client  sdk.Client
}

// errNoAnthropicKey is llm.ErrUnavailable with the way to fix it.
var errNoAnthropicKey = fmt.Errorf("%w: run `ant auth login` or set LLM_API_KEY or "+
	"ANTHROPIC_API_KEY, then restart the app", llm.ErrUnavailable)

// New reads credentials the way the SDK does: ANTHROPIC_API_KEY,
// ANTHROPIC_AUTH_TOKEN or an "ant auth login" profile. ANTHROPIC_BASE_URL is
// honoured. Options given here, such as option.WithAPIKey, come after those
// defaults and win over them.
func New(model string, opts ...option.RequestOption) *Anthropic {
	return &Anthropic{Model: model, client: sdk.NewClient(opts...)}
}

// ValidModel reports whether model looks like a Claude model id.
func (*Anthropic) ValidModel(model string) bool { return ValidModel(model) }

func (a *Anthropic) defaultModel() string {
	if a.Model == "" {
		return DefaultModel
	}
	return a.Model
}

// Status reports whether the default model can be reached with the credentials
// found, and where the requests go. Retrieving a model is free.
func (a *Anthropic) Status(ctx context.Context) llm.Status {
	ctx, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()
	var signedIn bool
	model, recipient := a.defaultModel(), "Anthropic"
	_, err := a.client.Models.Get(ctx, model, sdk.ModelGetParams{},
		option.WithMaxRetries(0), nameRecipient(&recipient), requireCredentials(&signedIn))
	return llm.Status{Available: err == nil, Model: model, Recipient: recipient}
}

// nameRecipient replaces name with the host of the request if it is not the
// Claude API. The address can come from a variable, an option or a profile, and
// only the request itself tells which one won.
func nameRecipient(name *string) option.RequestOption {
	return option.WithMiddleware(func(r *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		if r.URL.Host != ownHost {
			*name = r.URL.Host
		}
		return next(r)
	})
}

// Generate sends one request, without tools, and returns the text of the answer.
func (a *Anthropic) Generate(ctx context.Context, model string, prompt llm.Prompt) (string, error) {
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

	params := sdk.BetaMessageNewParams{
		Model:     model,
		MaxTokens: maxTokens,
		System:    []sdk.BetaTextBlockParam{{Text: prompt.System}},
		Messages: []sdk.BetaMessageParam{
			sdk.NewBetaUserMessage(sdk.NewBetaTextBlock(prompt.User)),
		},
	}
	if fallbackModels[model] {
		params.Betas = []sdk.AnthropicBeta{sdk.AnthropicBetaServerSideFallback2026_07_01}
		params.Fallbacks = sdk.BetaFallbacksParamOfDefault()
	}

	var signedIn bool
	msg, err := a.client.Beta.Messages.New(ctx, params, requireCredentials(&signedIn))
	if err != nil {
		return "", requestError(ctx, err, signedIn)
	}

	// The stop reason comes first: a refused or cut answer is not a practice text.
	switch msg.StopReason {
	case sdk.BetaStopReasonRefusal:
		return "", errors.New("the model refused to write this text")
	case sdk.BetaStopReasonMaxTokens, sdk.BetaStopReasonModelContextWindowExceeded:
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
			return nil, errNoAnthropicKey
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
		return llm.ErrTimeout
	case ctx.Err() != nil:
		return ctx.Err()
	}
	var apiErr *sdk.Error
	if errors.As(err, &apiErr) {
		detail := fmt.Sprintf("the Anthropic API returned %d %s", apiErr.StatusCode, apiErr.Type())
		if apiErr.RequestID != "" {
			detail += " (request " + apiErr.RequestID + ")"
		}
		switch apiErr.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			return fmt.Errorf("%w; %s", errNoAnthropicKey, detail)
		case http.StatusGatewayTimeout:
			return fmt.Errorf("%w; %s", llm.ErrTimeout, detail)
		}
		return errors.New(detail)
	}
	var netErr *url.Error
	if errors.As(err, &netErr) {
		return errors.New("cannot reach the Anthropic API")
	}
	if !signedIn {
		return errNoAnthropicKey
	}
	return errors.New("cannot read the answer of the Anthropic API")
}

// Provider registers this adapter. The key of the Anthropic API starts with
// "sk-ant-". With no key at all, the SDK looks up an "ant auth login" profile.
var Provider = llm.Provider{
	Name:   "anthropic",
	KeyEnv: []string{"ANTHROPIC_API_KEY"},
	OwnsKey: func(key string) bool {
		return strings.HasPrefix(key, "sk-ant-")
	},
	New: func(cfg llm.Config) (llm.Generator, error) {
		var opts []option.RequestOption
		if cfg.APIKey != "" {
			opts = append(opts, option.WithAPIKey(cfg.APIKey))
		}
		if cfg.BaseURL != "" {
			opts = append(opts, option.WithBaseURL(cfg.BaseURL))
		}
		return New(cfg.Model, opts...), nil
	},
}

var _ llm.Generator = (*Anthropic)(nil)
