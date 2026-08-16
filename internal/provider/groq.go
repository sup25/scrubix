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
		Delta        struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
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

	return groqRequest{
		Model:       req.Model,
		Messages:    messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		Stream:      req.Stream,
	}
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
		Usage: TokenUsage{
			PromptTokens:     gResp.Usage.PromptTokens,
			CompletionTokens: gResp.Usage.CompletionTokens,
			TotalTokens:      gResp.Usage.TotalTokens,
		},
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

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				out <- StreamChunk{Done: true}
				return
			}

			var gResp groqResponse
			if err := json.Unmarshal([]byte(data), &gResp); err != nil {
				out <- StreamChunk{Err: err}
				return
			}
			if len(gResp.Choices) == 0 {
				continue
			}

			content := gResp.Choices[0].Delta.Content
			if content == "" {
				continue
			}

			out <- StreamChunk{Content: content}
		}
	}()

	return out, nil
}

// cost — Groq free tier is $0, but keeping real pricing for future
func (g *GroqProvider) CalculateCost(usage TokenUsage) float64 {
	// llama-3.3-70b pricing example
	const inputPricePerMillion = 0.59
	const outputPricePerMillion = 0.79

	inputCost := float64(usage.PromptTokens) / 1_000_000 * inputPricePerMillion
	outputCost := float64(usage.CompletionTokens) / 1_000_000 * outputPricePerMillion
	return inputCost + outputCost
}
