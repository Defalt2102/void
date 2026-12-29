package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Runpod has no documentation for the endpoint of Deep Cogito v2 Llama 70B.
// What its endpoints accept differs, so the format is a setting:
//
//   - prompt: input.prompt with the parameters next to it, as documented for
//     Runpod's other text endpoints, like Cogito 671B's until it was removed.
//     The prompt gets Llama 3's chat template, which such endpoints don't apply.
//   - messages: input.messages with the parameters next to it.
//   - vllm: input.messages with input.sampling_params, as documented for
//     Runpod's vLLM workers.
const (
	InputFormatPrompt   = "prompt"
	InputFormatMessages = "messages"
	InputFormatVLLM     = "vllm"
)

const (
	// ModeSync uses /runsync, and /status if the job takes longer than that.
	ModeSync = "sync"
	// ModeAsync uses /run and /status.
	ModeAsync = "async"
)

const (
	maxPollInterval   = 5 * time.Second
	maxRateLimitTries = 3
	maxPollFailures   = 5
)

type runpodProvider struct {
	cfg Config
	t   *transport
}

func newRunpod(cfg Config, t *transport) (Provider, error) {
	if cfg.InputFormat == "" {
		cfg.InputFormat = InputFormatPrompt
	}
	switch cfg.InputFormat {
	case InputFormatPrompt, InputFormatMessages, InputFormatVLLM:
	default:
		return nil, fmt.Errorf("unknown input_format %q", cfg.InputFormat)
	}
	if cfg.Mode == "" {
		cfg.Mode = ModeSync
	}
	if cfg.Mode != ModeSync && cfg.Mode != ModeAsync {
		return nil, fmt.Errorf("unknown mode %q", cfg.Mode)
	}
	if cfg.Stream && cfg.InputFormat != InputFormatVLLM {
		return nil, errors.New("Runpod only documents streaming for the vllm input_format")
	}
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 500 * time.Millisecond
	}
	return &runpodProvider{cfg: cfg, t: t}, nil
}

type runpodJob struct {
	ID     string          `json:"id"`
	Status string          `json:"status"`
	Output json.RawMessage `json:"output"`
	Error  json.RawMessage `json:"error"`
	Stream []struct {
		Output json.RawMessage `json:"output"`
	} `json:"stream"`
}

func (p *runpodProvider) input(req Request) map[string]any {
	messages := req.Messages
	if req.Sampling.Reasoning {
		// How Cogito's models are told to think.
		messages = append([]Message{{Role: RoleSystem, Content: "Enable deep thinking subroutine."}}, messages...)
	}
	messages = mergeSystem(messages)

	if p.cfg.InputFormat == InputFormatVLLM {
		return map[string]any{
			"messages":        messages,
			"sampling_params": p.cfg.params(req.Sampling, allParams, nil),
			"stream":          p.cfg.Stream,
		}
	}

	// The ones documented for text endpoints.
	input := p.cfg.params(req.Sampling, []string{ParamTemperature, ParamTopP, ParamTopK, ParamMaxTokens}, nil)
	if p.cfg.InputFormat == InputFormatMessages {
		input["messages"] = messages
	} else {
		input["prompt"] = llama3Prompt(messages)
	}
	return input
}

func mergeSystem(messages []Message) []Message {
	var res []Message
	for _, m := range messages {
		if n := len(res); n > 0 && m.Role == RoleSystem && res[n-1].Role == RoleSystem {
			res[n-1].Content += "\n\n" + m.Content
			continue
		}
		res = append(res, m)
	}
	return res
}

func llama3Prompt(messages []Message) string {
	var b strings.Builder
	b.WriteString("<|begin_of_text|>")
	for _, m := range messages {
		fmt.Fprintf(&b, "<|start_header_id|>%s<|end_header_id|>\n\n%s<|eot_id|>", m.Role, StripSpecialTokens(m.Content))
	}
	b.WriteString("<|start_header_id|>assistant<|end_header_id|>\n\n")
	return b.String()
}

func (p *runpodProvider) Generate(ctx context.Context, req Request) (*Response, error) {
	path := "/runsync"
	if p.cfg.Mode == ModeAsync || p.cfg.Stream {
		path = "/run"
	}
	job, err := p.submit(ctx, path, map[string]any{"input": p.input(req)})
	if err != nil {
		return nil, err
	}

	var res *Response
	if p.cfg.Stream {
		res, err = p.stream(ctx, job)
	} else {
		res, err = p.wait(ctx, job)
	}
	if ctx.Err() != nil && job.ID != "" && !finished(job.Status) {
		p.cancel(job.ID)
	}
	return res, err
}

// submit only tries again when Runpod turned the job away for the rate limit.
// After other errors the job may be queued, and a second one costs again.
func (p *runpodProvider) submit(ctx context.Context, path string, body any) (*runpodJob, error) {
	for try := 1; ; try++ {
		var job runpodJob
		err := p.t.doJSON(ctx, http.MethodPost, p.cfg.BaseURL+path, body, &job)
		if err == nil {
			return &job, nil
		}
		var e *Error
		if !errors.As(err, &e) || e.Kind != ErrorRateLimited || try == maxRateLimitTries {
			return nil, err
		}
		backoff := p.cfg.PollInterval << try
		if err := sleep(ctx, backoff+rand.N(backoff)); err != nil {
			e.Message += ", gave up waiting"
			return nil, e
		}
	}
}

// wait checks on the job until it's done.
func (p *runpodProvider) wait(ctx context.Context, job *runpodJob) (*Response, error) {
	interval := p.cfg.PollInterval
	failures := 0
	for {
		switch job.Status {
		case "COMPLETED":
			return parseRunpodOutput(job.Output)
		case "FAILED", "CANCELLED", "TIMED_OUT":
			return nil, p.jobError(job)
		case "IN_QUEUE", "IN_PROGRESS":
			if job.ID == "" {
				return nil, &Error{Kind: ErrorResponse, Message: "the queued job has no ID"}
			}
		default:
			return nil, &Error{Kind: ErrorResponse, Message: "unknown job status " + snippet(job.Status)}
		}

		if err := sleep(ctx, interval); err != nil {
			return nil, err
		}
		interval = min(interval*3/2, maxPollInterval)

		var next runpodJob
		err := p.t.doJSON(ctx, http.MethodGet, p.cfg.BaseURL+"/status/"+url.PathEscape(job.ID), nil, &next)
		if err != nil {
			// Asking again costs nothing.
			failures++
			if ctx.Err() != nil || failures == maxPollFailures || !temporary(err) {
				return nil, billed(err)
			}
			continue
		}
		failures = 0
		job.Status, job.Output, job.Error = next.Status, next.Output, next.Error
	}
}

// stream collects the parts of the answer as the worker sends them, so there's
// something to show if it breaks off.
func (p *runpodProvider) stream(ctx context.Context, job *runpodJob) (*Response, error) {
	if job.ID == "" {
		return nil, &Error{Kind: ErrorResponse, Message: "the queued job has no ID"}
	}
	var res Response
	partial := func(err error) (*Response, error) {
		if text := cleanText(res.Text); text != "" {
			res.Text, res.Partial = text, true
			return &res, nil
		}
		return nil, billed(err)
	}

	interval := p.cfg.PollInterval
	for {
		var next runpodJob
		err := p.t.doJSON(ctx, http.MethodGet, p.cfg.BaseURL+"/stream/"+url.PathEscape(job.ID), nil, &next)
		if err != nil {
			return partial(err)
		}
		for _, part := range next.Stream {
			out, err := decodeOutput(part.Output)
			if err != nil {
				return partial(err)
			}
			res.Text += out.Text
			// Each part has the usage up to it.
			res.InputTokens = max(res.InputTokens, out.InputTokens)
			res.OutputTokens = max(res.OutputTokens, out.OutputTokens)
			res.CostUSD = max(res.CostUSD, out.CostUSD)
		}
		job.Status = next.Status
		switch next.Status {
		case "COMPLETED":
			res.Text = cleanText(res.Text)
			if res.Text == "" {
				return nil, errEmpty()
			}
			return &res, nil
		case "FAILED", "CANCELLED", "TIMED_OUT":
			return partial(p.jobError(&next))
		}
		if len(next.Stream) == 0 {
			if err := sleep(ctx, interval); err != nil {
				return partial(err)
			}
			interval = min(interval*3/2, maxPollInterval)
		}
	}
}

func (p *runpodProvider) jobError(job *runpodJob) error {
	message := "the job " + strings.ToLower(job.Status)
	if len(job.Error) > 0 && string(job.Error) != "null" {
		message += ": " + p.t.redact(snippet(string(job.Error)))
	}
	kind := ErrorUnavailable
	if job.Status == "TIMED_OUT" {
		kind = ErrorTimeout
	}
	// "You will not be charged for failed generations", says Runpod.
	return &Error{Kind: kind, Message: message, NotBilled: job.Status == "FAILED"}
}

// cancel stops a job nobody waits for anymore, so it doesn't keep costing.
func (p *runpodProvider) cancel(jobID string) {
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	if resp, err := p.t.do(ctx, http.MethodPost, p.cfg.BaseURL+"/cancel/"+url.PathEscape(jobID), nil); err == nil {
		resp.Body.Close()
	}
}

func finished(status string) bool {
	switch status {
	case "COMPLETED", "FAILED", "CANCELLED", "TIMED_OUT":
		return true
	}
	return false
}

func temporary(err error) bool {
	var e *Error
	return errors.As(err, &e) && (e.Kind == ErrorRateLimited || e.Kind == ErrorUnavailable || e.Kind == ErrorTimeout)
}

// billed marks an error from after the job was accepted.
func billed(err error) error {
	var e *Error
	if errors.As(err, &e) {
		copied := *e
		copied.NotBilled = false
		return &copied
	}
	return err
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return &Error{Kind: ErrorTimeout, Message: "the model didn't answer in time"}
	case <-timer.C:
		return nil
	}
}

func errEmpty() error {
	return &Error{Kind: ErrorResponse, Message: "the model's answer is empty"}
}

func parseRunpodOutput(raw json.RawMessage) (*Response, error) {
	res, err := decodeOutput(raw)
	if err != nil {
		return nil, err
	}
	res.Text = cleanText(res.Text)
	if res.Text == "" {
		return nil, errEmpty()
	}
	return res, nil
}

type runpodOutput struct {
	Choices []struct {
		Tokens  []string `json:"tokens"`
		Text    string   `json:"text"`
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
	Text  string  `json:"text"`
	Cost  float64 `json:"cost"`
	Usage struct {
		Input            int `json:"input"`
		Output           int `json:"output"`
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
	Error json.RawMessage `json:"error"`
}

// decodeOutput reads the output of a job. Runpod documents a list with one
// output that has choices of tokens. Workers can also answer like OpenAI's
// API, or with only the text.
func decodeOutput(raw json.RawMessage) (*Response, error) {
	invalid := &Error{Kind: ErrorResponse, Message: "the output has an unknown format"}

	var text string
	if json.Unmarshal(raw, &text) == nil {
		return &Response{Text: text}, nil
	}

	var parts []json.RawMessage
	if json.Unmarshal(raw, &parts) == nil {
		var res Response
		for _, part := range parts {
			out, err := decodeOutput(part)
			if err != nil {
				return nil, err
			}
			res.Text += out.Text
			res.InputTokens = max(res.InputTokens, out.InputTokens)
			res.OutputTokens += out.OutputTokens
			res.CostUSD += out.CostUSD
		}
		return &res, nil
	}

	var out runpodOutput
	if json.Unmarshal(raw, &out) != nil {
		return nil, invalid
	}
	if len(out.Error) > 0 && string(out.Error) != "null" {
		return nil, &Error{Kind: ErrorRejected, Message: snippet(string(out.Error))}
	}
	if len(out.Choices) == 0 && out.Text == "" {
		return nil, invalid
	}
	res := &Response{
		Text:         out.Text,
		CostUSD:      out.Cost,
		InputTokens:  max(out.Usage.Input, out.Usage.PromptTokens),
		OutputTokens: max(out.Usage.Output, out.Usage.CompletionTokens),
	}
	if len(out.Choices) > 0 {
		c := out.Choices[0]
		res.Text += strings.Join(c.Tokens, "") + c.Text + c.Message.Content + c.Delta.Content
	}
	return res, nil
}
