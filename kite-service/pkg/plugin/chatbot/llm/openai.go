package llm

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// openAIProvider works with every service that has OpenAI's chat completions
// API, like OpenRouter, vLLM and LM Studio.
type openAIProvider struct {
	cfg Config
	t   *transport
}

type openAIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int     `json:"prompt_tokens"`
		CompletionTokens int     `json:"completion_tokens"`
		Cost             float64 `json:"cost"`
	} `json:"usage"`
}

func (p *openAIProvider) Generate(ctx context.Context, req Request) (*Response, error) {
	body := p.cfg.params(req.Sampling, []string{ParamTemperature, ParamTopP, ParamMaxTokens}, nil)
	body["model"] = p.cfg.Model
	body["messages"] = mergeSystem(req.Messages)
	body["stream"] = p.cfg.Stream
	url := p.cfg.BaseURL + "/chat/completions"

	var res Response
	cut := false
	if !p.cfg.Stream {
		var out openAIResponse
		if err := p.t.doJSON(ctx, http.MethodPost, url, body, &out); err != nil {
			return nil, err
		}
		res.add(out)
		return finish(&res, nil, out.cut())
	}

	resp, err := p.t.do(ctx, http.MethodPost, url, body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	err = readLines(resp.Body, func(line string) (bool, error) {
		data, ok := strings.CutPrefix(line, "data:")
		if !ok {
			return false, nil
		}
		data = strings.TrimSpace(data)
		if data == "[DONE]" {
			return true, nil
		}
		var out openAIResponse
		if err := json.Unmarshal([]byte(data), &out); err != nil {
			return false, &Error{Kind: ErrorResponse, Message: "the stream isn't valid"}
		}
		res.add(out)
		cut = cut || out.cut()
		return false, nil
	})
	return finish(&res, streamError(ctx, p.t, err), cut)
}

// cut is whether the answer ended because it reached max_tokens.
func (r openAIResponse) cut() bool {
	return len(r.Choices) > 0 && r.Choices[0].FinishReason == "length"
}

func (r *Response) add(out openAIResponse) {
	if len(out.Choices) > 0 {
		r.Text += out.Choices[0].Message.Content + out.Choices[0].Delta.Content
	}
	r.InputTokens = max(r.InputTokens, out.Usage.PromptTokens)
	r.OutputTokens = max(r.OutputTokens, out.Usage.CompletionTokens)
	r.CostUSD = max(r.CostUSD, out.Usage.Cost)
}

// finish cleans the text up. If the stream broke off, what came before counts.
// cut is whether the answer reached max_tokens.
func finish(res *Response, err error, cut bool) (*Response, error) {
	res.Text = cleanText(res.Text)
	switch {
	case res.Text != "":
		res.Partial = err != nil
		return res, nil
	case err != nil:
		return nil, err
	case cut:
		return nil, &Error{Kind: ErrorResponse, Message: "the model used up its tokens before it answered, most likely by thinking. Raise its thinking_tokens"}
	default:
		return nil, errEmpty()
	}
}

func streamError(ctx context.Context, t *transport, err error) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*Error); ok {
		return e
	}
	return t.transportError(ctx, err)
}

// readLines calls handle with each line until it's done. A stream that ends
// before that is an error.
func readLines(r io.Reader, handle func(line string) (done bool, err error)) error {
	scanner := bufio.NewScanner(io.LimitReader(r, maxResponseSize))
	scanner.Buffer(nil, 1<<20)
	for scanner.Scan() {
		done, err := handle(scanner.Text())
		if err != nil || done {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return io.ErrUnexpectedEOF
}
