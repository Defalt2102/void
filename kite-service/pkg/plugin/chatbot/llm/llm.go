// Package llm sends chat requests to language models. The chatbot only knows
// the Provider interface, so models can move between services by changing the
// config.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

type Message struct {
	Role    Role   `json:"role"`
	Content string `json:"content"`
}

// Sampling are the settings of a generation. Providers only send the ones
// their service supports, see Config.Parameters.
type Sampling struct {
	Temperature       float64
	TopP              float64
	TopK              int
	RepetitionPenalty float64
	MaxTokens         int
	// Reasoning lets the model think before it answers. The thoughts are
	// never part of Response.Text.
	Reasoning bool
}

type Request struct {
	Messages []Message
	Sampling Sampling
	// ContextSize is how many tokens the prompt and the answer can have
	// together, for services that size the context per request.
	ContextSize int
}

type Response struct {
	Text string
	// InputTokens and OutputTokens are zero if the service didn't say.
	InputTokens  int
	OutputTokens int
	// CostUSD is what the service says the request cost, zero if it didn't.
	CostUSD float64
	// Partial is set when a stream broke off after it had sent text.
	Partial bool
}

type Provider interface {
	Generate(ctx context.Context, req Request) (*Response, error)
}

// The names of the parameters in Config.Parameters.
const (
	ParamTemperature       = "temperature"
	ParamTopP              = "top_p"
	ParamTopK              = "top_k"
	ParamRepetitionPenalty = "repetition_penalty"
	ParamMaxTokens         = "max_tokens"
)

var allParams = []string{ParamTemperature, ParamTopP, ParamTopK, ParamRepetitionPenalty, ParamMaxTokens}

// Kinds of providers.
const (
	KindRunpod = "runpod"
	KindOpenAI = "openai"
	KindOllama = "ollama"
	// KindMock answers without sending anything, for trying the chatbot out.
	KindMock = "mock"
)

type Config struct {
	Kind    string
	BaseURL string
	// Model is the name of the model at the service. Runpod's endpoints have
	// one model, so they don't need it.
	Model  string
	APIKey string
	// Parameters are the sampling parameters the service accepts, or empty
	// for the ones known to work with the kind.
	Parameters []string
	Stream     bool

	// InputFormat and Mode are only for Runpod, see runpod.go.
	InputFormat string
	Mode        string
	// PollInterval is how often a queued Runpod job is checked at first.
	PollInterval time.Duration

	HTTPClient *http.Client
}

// New returns the provider of the config.
func New(cfg Config) (Provider, error) {
	if cfg.Kind == KindMock {
		return mockProvider{}, nil
	}
	if err := checkBaseURL(cfg.BaseURL, cfg.APIKey); err != nil {
		return nil, err
	}
	for _, p := range cfg.Parameters {
		if !slices.Contains(allParams, p) {
			return nil, fmt.Errorf("unknown parameter %q", p)
		}
	}
	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")

	client := &http.Client{}
	if cfg.HTTPClient != nil {
		copied := *cfg.HTTPClient
		client = &copied
	}
	// A redirect could take the API key and the conversation elsewhere.
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	t := &transport{client: client, apiKey: cfg.APIKey}

	switch cfg.Kind {
	case KindRunpod:
		return newRunpod(cfg, t)
	case KindOpenAI:
		return &openAIProvider{cfg: cfg, t: t}, nil
	case KindOllama:
		return &ollamaProvider{cfg: cfg, t: t}, nil
	default:
		return nil, fmt.Errorf("unknown provider %q", cfg.Kind)
	}
}

// checkBaseURL makes sure an API key is never sent unencrypted over a network.
func checkBaseURL(raw string, apiKey string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return errors.New("base_url has to be a full http or https address")
	}
	if u.User != nil {
		return errors.New("base_url can't contain credentials")
	}
	if u.Scheme == "http" && apiKey != "" {
		ip := net.ParseIP(u.Hostname())
		if u.Hostname() != "localhost" && (ip == nil || !ip.IsLoopback()) {
			return errors.New("base_url has to use https when there's an API key")
		}
	}
	return nil
}

type ErrorKind string

const (
	ErrorAuth        ErrorKind = "auth"
	ErrorRateLimited ErrorKind = "rate_limited"
	ErrorRejected    ErrorKind = "rejected"
	ErrorTimeout     ErrorKind = "timeout"
	ErrorUnavailable ErrorKind = "unavailable"
	ErrorResponse    ErrorKind = "invalid_response"
)

// Error is a failed request. Its message never contains the API key.
type Error struct {
	Kind    ErrorKind
	Message string
	// NotBilled is set when the service surely didn't run the request.
	NotBilled bool
}

func (e *Error) Error() string { return string(e.Kind) + ": " + e.Message }

// transport sends JSON requests with the API key.
type transport struct {
	client *http.Client
	apiKey string
}

const maxResponseSize = 4 << 20

// do sends the request and returns the response of a successful one. The
// caller closes its body.
func (t *transport) do(ctx context.Context, method, url string, body any) (*http.Response, error) {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, &Error{Kind: ErrorRejected, Message: "the request can't be encoded", NotBilled: true}
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, reader)
	if err != nil {
		return nil, &Error{Kind: ErrorRejected, Message: "the request can't be created", NotBilled: true}
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if t.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+t.apiKey)
	}

	resp, err := t.client.Do(req)
	if err != nil {
		return nil, t.transportError(ctx, err)
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return resp, nil
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	res := &Error{Message: fmt.Sprintf("status %d: %s", resp.StatusCode, t.redact(snippet(string(raw))))}
	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		res.Kind, res.NotBilled = ErrorAuth, true
	case resp.StatusCode == http.StatusTooManyRequests:
		res.Kind, res.NotBilled = ErrorRateLimited, true
	case resp.StatusCode >= 500:
		// It may have run the request before it failed.
		res.Kind = ErrorUnavailable
	default:
		res.Kind, res.NotBilled = ErrorRejected, true
	}
	return nil, res
}

// doJSON is do for responses with one JSON value.
func (t *transport) doJSON(ctx context.Context, method, url string, body, res any) error {
	resp, err := t.do(ctx, method, url, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize))
	if err != nil {
		return t.transportError(ctx, err)
	}
	if err := json.Unmarshal(raw, res); err != nil {
		return &Error{Kind: ErrorResponse, Message: "the response isn't valid JSON"}
	}
	return nil
}

func (t *transport) transportError(ctx context.Context, err error) error {
	var netErr net.Error
	if ctx.Err() != nil || (errors.As(err, &netErr) && netErr.Timeout()) {
		return &Error{Kind: ErrorTimeout, Message: "the model didn't answer in time"}
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Op == "dial" {
		return &Error{Kind: ErrorUnavailable, Message: "can't connect to the service", NotBilled: true}
	}
	return &Error{Kind: ErrorUnavailable, Message: "the connection failed"}
}

func (t *transport) redact(s string) string {
	if t.apiKey == "" {
		return s
	}
	return strings.ReplaceAll(s, t.apiKey, "[redacted]")
}

func snippet(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 200 {
		return string(r[:200]) + "…"
	}
	return s
}

// params returns the sampling parameters the service supports, by the names
// it has for them.
func (c Config) params(s Sampling, defaults []string, names map[string]string) map[string]any {
	supported := c.Parameters
	if len(supported) == 0 {
		supported = defaults
	}
	values := map[string]any{
		ParamTemperature:       s.Temperature,
		ParamTopP:              s.TopP,
		ParamTopK:              s.TopK,
		ParamRepetitionPenalty: s.RepetitionPenalty,
		ParamMaxTokens:         s.MaxTokens,
	}
	res := make(map[string]any, len(supported))
	for _, p := range supported {
		name := p
		if n, ok := names[p]; ok {
			name = n
		}
		res[name] = values[p]
	}
	return res
}

var thoughts = regexp.MustCompile(`(?s)<think>.*?(</think>|$)`)

// cleanText removes a model's thoughts and what's left of its chat template.
func cleanText(s string) string {
	s = thoughts.ReplaceAllString(s, "")
	if _, after, ok := strings.Cut(s, "</think>"); ok {
		s = after
	}
	return strings.TrimSpace(StripSpecialTokens(s))
}

var specialTokens = regexp.MustCompile(`<\|[^|<>\n]{0,64}\|>|</?s>|\[/?INST\]|<</?SYS>>|</?think>|<(?:start|end)_of_turn>`)

// StripSpecialTokens removes tokens with a meaning in chat templates, so text
// from users can't end its turn and continue as someone else. Removing one
// can form another, so it repeats until none are left.
func StripSpecialTokens(s string) string {
	for {
		next := specialTokens.ReplaceAllString(s, "")
		if next == s {
			return s
		}
		s = next
	}
}

type mockProvider struct{}

func (mockProvider) Generate(_ context.Context, req Request) (*Response, error) {
	return &Response{Text: "This is a test reply, no model was asked~ (⁄ ⁄•⁄ω⁄•⁄ ⁄)"}, nil
}
