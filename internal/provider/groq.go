package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const groqBaseURL = "https://api.groq.com/openai/v1"

type GroqProvider struct {
	apiKey string
	client *http.Client
}

func NewGroqProvider(apiKey string) *GroqProvider {
	return &GroqProvider{
		apiKey: apiKey,
		client: &http.Client{},
	}
}

func (g *GroqProvider) Name() string { return "groq" }

// Groq uses OpenAI's exact wire format — much simpler than Gemini
type groqMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type groqRequest struct {
	Model       string        `json:"model"`
	Messages    []groqMessage `json:"messages"`
	Temperature float32       `json:"temperature,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Stream      bool          `json:"stream,omitempty"`

	ReasoningEffort string `json:"reasoning_effort,omitempty"`

	StreamOptions *groqStreamOptions `json:"stream_options,omitempty"`
}

type groqStreamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

type groqUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// groqStreamChunk is one streamed event. Usage arrives near the end of the
// stream, under x_groq or at the top level (OpenAI's position), and possibly on
// a chunk with no choices.
type groqStreamChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage *groqUsage `json:"usage"`
	XGroq struct {
		Usage *groqUsage `json:"usage"`
		Error string     `json:"error"` // why the stream was stopped early
	} `json:"x_groq"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (c *groqStreamChunk) usage() *TokenUsage {
	u := c.XGroq.Usage
	if u == nil {
		u = c.Usage
	}
	if u == nil {
		return nil
	}
	usage := TokenUsage(*u)
	return &usage
}

func (c *groqStreamChunk) err() error {
	if c.Error != nil {
		return fmt.Errorf("groq stream error: %s", c.Error.Message)
	}
	if c.XGroq.Error != "" {
		return fmt.Errorf("groq stream error: %s", c.XGroq.Error)
	}
	return nil
}

type groqResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage groqUsage `json:"usage"`
}

// groqErrorResponse mirrors the OpenAI-compatible error shape Groq returns
// on non-2xx responses, e.g.:
// {"error": {"message": "Rate limit reached...", "type": "rate_limit_error", "code": "rate_limit_exceeded"}}
type groqErrorResponse struct {
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    string `json:"code"`
	} `json:"error"`
}

// parseGroqError builds a typed ProviderError from a non-2xx Groq response,
// preferring the parsed "message" field and falling back to the raw body
// if the response isn't in the expected shape.
func parseGroqError(statusCode int, body []byte) error {
	message := string(body)

	var ge groqErrorResponse
	if err := json.Unmarshal(body, &ge); err == nil && ge.Error.Message != "" {
		message = ge.Error.Message
	}

	return &ProviderError{
		Provider:   "groq",
		StatusCode: statusCode,
		Message:    message,
	}
}

// lowReasoningBelow is the max_tokens under which gpt-oss gets low reasoning
// effort. Its reasoning counts toward max_tokens, so at the default effort a
// small limit can be used up before any answer is written.
const lowReasoningBelow = 1024

func reasoningEffort(req *UnifiedRequest) string {
	if req.ReasoningEffort != "" {
		return req.ReasoningEffort
	}
	if req.MaxTokens > 0 && req.MaxTokens < lowReasoningBelow &&
		strings.HasPrefix(strings.ToLower(req.Model), "openai/gpt-oss") {
		return "low"
	}
	return ""
}

// translation: UnifiedRequest -> groqRequest
func toGroqRequest(req *UnifiedRequest) groqRequest {
	messages := make([]groqMessage, len(req.Messages))
	for i, m := range req.Messages {
		messages[i] = groqMessage{
			Role:    string(m.Role),
			Content: m.Content,
		}
	}

	// inject system message if present
	if req.System != "" {
		messages = append([]groqMessage{{Role: "system", Content: req.System}}, messages...)
	}

	gReq := groqRequest{
		Model:       req.Model,
		Messages:    messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		Stream:      req.Stream,

		ReasoningEffort: reasoningEffort(req),
	}
	if req.Stream {
		gReq.StreamOptions = &groqStreamOptions{IncludeUsage: true}
	}
	return gReq
}

// non-streaming
func (g *GroqProvider) ChatCompletion(ctx context.Context, req *UnifiedRequest) (*UnifiedResponse, error) {
	body, err := json.Marshal(toGroqRequest(req))
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, groqBaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+g.apiKey)

	resp, err := g.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, parseGroqError(resp.StatusCode, respBody)
	}

	var gResp groqResponse
	if err := json.Unmarshal(respBody, &gResp); err != nil {
		return nil, err
	}
	if len(gResp.Choices) == 0 {
		return nil, fmt.Errorf("groq returned no choices")
	}

	return &UnifiedResponse{
		ID:           gResp.ID,
		Model:        gResp.Model,
		Content:      gResp.Choices[0].Message.Content,
		FinishReason: gResp.Choices[0].FinishReason,
		Usage:        TokenUsage(gResp.Usage),
	}, nil
}

// streaming
func (g *GroqProvider) StreamChatCompletion(ctx context.Context, req *UnifiedRequest) (<-chan StreamChunk, error) {
	body, err := json.Marshal(toGroqRequest(req))
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, groqBaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+g.apiKey)

	resp, err := g.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		defer func() { _ = resp.Body.Close() }()
		respBody, _ := io.ReadAll(resp.Body)
		return nil, parseGroqError(resp.StatusCode, respBody)
	}

	out := make(chan StreamChunk)

	go func() {
		defer func() { _ = resp.Body.Close() }()
		defer close(out)

		var usage *TokenUsage // sent with the last chunk, whether Done or Err
		var finishReason string
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				sendChunk(ctx, out, StreamChunk{Done: true, FinishReason: finishReason, Usage: usage})
				return
			}

			var chunk groqStreamChunk
			if err := json.Unmarshal([]byte(data), &chunk); err != nil {
				sendChunk(ctx, out, StreamChunk{Err: err, Usage: usage})
				return
			}
			if u := chunk.usage(); u != nil {
				usage = u
			}
			if err := chunk.err(); err != nil {
				sendChunk(ctx, out, StreamChunk{Err: err, Usage: usage})
				return
			}
			if len(chunk.Choices) == 0 {
				continue
			}
			if r := chunk.Choices[0].FinishReason; r != "" {
				finishReason = r
			}
			if chunk.Choices[0].Delta.Content == "" {
				continue
			}

			if !sendChunk(ctx, out, StreamChunk{Content: chunk.Choices[0].Delta.Content}) {
				return
			}
		}

		// Only [DONE] ends a complete stream, so getting here means it was cut short.
		err := scanner.Err()
		if err == nil {
			err = io.ErrUnexpectedEOF
		}
		sendChunk(ctx, out, StreamChunk{Err: err, Usage: usage})
	}()

	return out, nil
}

// cost — Groq free tier is $0, but keeping real pricing for future.
// Prices are per million tokens, from console.groq.com/docs/models.
// Models without a known price are costed as gpt-oss-120b.
func (g *GroqProvider) CalculateCost(model string, usage TokenUsage) float64 {
	inputPricePerMillion, outputPricePerMillion := 0.33, 0.71
	if strings.EqualFold(model, "openai/gpt-oss-20b") {
		inputPricePerMillion, outputPricePerMillion = 0.17, 0.36
	}

	inputCost := float64(usage.PromptTokens) / 1_000_000 * inputPricePerMillion
	outputCost := float64(usage.CompletionTokens) / 1_000_000 * outputPricePerMillion
	return inputCost + outputCost
}
