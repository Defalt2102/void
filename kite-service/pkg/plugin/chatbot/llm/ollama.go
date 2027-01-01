package llm

import (
	"context"
	"encoding/json"
	"net/http"
)

// ollamaProvider uses the API of a local Ollama.
type ollamaProvider struct {
	cfg Config
	t   *transport
}

type ollamaResponse struct {
	Message struct {
		Content string `json:"content"`
	} `json:"message"`
	Done            bool `json:"done"`
	PromptEvalCount int  `json:"prompt_eval_count"`
	EvalCount       int  `json:"eval_count"`
}

func (p *ollamaProvider) Generate(ctx context.Context, req Request) (*Response, error) {
	options := p.cfg.params(req.Sampling, allParams, map[string]string{
		ParamMaxTokens:         "num_predict",
		ParamRepetitionPenalty: "repeat_penalty",
	})
	if req.ContextSize > 0 {
		// Ollama cuts prompts to a small default otherwise.
		options["num_ctx"] = req.ContextSize
	}
	body := map[string]any{
		"model":    p.cfg.Model,
		"messages": mergeSystem(req.Messages),
		"stream":   p.cfg.Stream,
		"options":  options,
	}
	if req.Sampling.Reasoning {
		body["think"] = true
	}

	resp, err := p.t.do(ctx, http.MethodPost, p.cfg.BaseURL+"/api/chat", body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Without streaming, it's one line that's done.
	var res Response
	err = readLines(resp.Body, func(line string) (bool, error) {
		if line == "" {
			return false, nil
		}
		var out ollamaResponse
		if err := json.Unmarshal([]byte(line), &out); err != nil {
			return false, &Error{Kind: ErrorResponse, Message: "the response isn't valid JSON"}
		}
		res.Text += out.Message.Content
		res.InputTokens = max(res.InputTokens, out.PromptEvalCount)
		res.OutputTokens = max(res.OutputTokens, out.EvalCount)
		return out.Done, nil
	})
	return finish(&res, streamError(ctx, p.t, err), false)
}
