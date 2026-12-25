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

const geminiBaseURL = "https://generativelanguage.googleapis.com/v1beta"

type GeminiProvider struct {
	apiKey string
	client *http.Client
}

func NewGeminiProvider(apiKey string) *GeminiProvider {
	return &GeminiProvider{
		apiKey: apiKey,
		client: &http.Client{},
	}
}

func (g *GeminiProvider) Name() string { return "gemini" }

// --- Gemini wire format ---

type geminiPart struct {
	Text string `json:"text"`
}

type geminiContent struct {
	Role  string       `json:"role"`
	Parts []geminiPart `json:"parts"`
}

type geminiRequest struct {
	Contents          []geminiContent `json:"contents"`
	SystemInstruction *geminiContent  `json:"systemInstruction,omitempty"`
	GenerationConfig  geminiGenConfig `json:"generationConfig,omitempty"`
}

type geminiGenConfig struct {
	Temperature     float32 `json:"temperature,omitempty"`
	MaxOutputTokens int     `json:"maxOutputTokens,omitempty"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []geminiPart `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
	UsageMetadata struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
		TotalTokenCount      int `json:"totalTokenCount"`
	} `json:"usageMetadata"`
}

// geminiErrorResponse is the error shape Gemini returns on non-2xx responses:
// {"error": {"code": 429, "message": "Quota exceeded...", "status": "RESOURCE_EXHAUSTED"}}
type geminiErrorResponse struct {
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

// parseGeminiError builds a typed ProviderError from a non-2xx response,
// falling back to the raw body if it isn't in the expected shape.
func parseGeminiError(statusCode int, body []byte) error {
	message := string(body)

	var ge geminiErrorResponse
	if err := json.Unmarshal(body, &ge); err == nil && ge.Error.Message != "" {
		message = ge.Error.Message
	}

	return &ProviderError{
		Provider:   "gemini",
		StatusCode: statusCode,
		Message:    message,
	}
}

// --- translation: UnifiedRequest -> geminiRequest ---

func toGeminiRequest(req *UnifiedRequest) geminiRequest {
	gReq := geminiRequest{
		GenerationConfig: geminiGenConfig{
			Temperature:     req.Temperature,
			MaxOutputTokens: req.MaxTokens,
		},
	}

	if req.System != "" {
		gReq.SystemInstruction = &geminiContent{
			Parts: []geminiPart{{Text: req.System}},
		}
	}

	for _, m := range req.Messages {
		role := "user"
		if m.Role == RoleAssistant {
			role = "model"
		}
		gReq.Contents = append(gReq.Contents, geminiContent{
			Role:  role,
			Parts: []geminiPart{{Text: m.Content}},
		})
	}
	return gReq
}

// --- non-streaming ---

func (g *GeminiProvider) ChatCompletion(ctx context.Context, req *UnifiedRequest) (*UnifiedResponse, error) {
	body, err := json.Marshal(toGeminiRequest(req))
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/models/%s:generateContent", geminiBaseURL, req.Model)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	// Never put the key in the URL: network errors include the URL, and those
	// end up in logs and audit entries.
	httpReq.Header.Set("x-goog-api-key", g.apiKey)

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
		return nil, parseGeminiError(resp.StatusCode, respBody)
	}

	var gResp geminiResponse
	if err := json.Unmarshal(respBody, &gResp); err != nil {
		return nil, err
	}
	if len(gResp.Candidates) == 0 {
		return nil, fmt.Errorf("gemini returned no candidates")
	}

	var content strings.Builder
	for _, p := range gResp.Candidates[0].Content.Parts {
		content.WriteString(p.Text)
	}

	return &UnifiedResponse{
		Model:        req.Model,
		Content:      content.String(),
		FinishReason: gResp.Candidates[0].FinishReason,
		Usage: TokenUsage{
			PromptTokens:     gResp.UsageMetadata.PromptTokenCount,
			CompletionTokens: gResp.UsageMetadata.CandidatesTokenCount,
			TotalTokens:      gResp.UsageMetadata.TotalTokenCount,
		},
	}, nil
}

// --- streaming ---

// openAIFinishReason translates Gemini's finishReason for streamed chunks.
func openAIFinishReason(reason string) string {
	switch reason {
	case "MAX_TOKENS":
		return "length"
	case "SAFETY", "RECITATION", "BLOCKLIST", "PROHIBITED_CONTENT", "SPII":
		return "content_filter"
	default:
		return "stop"
	}
}

func (g *GeminiProvider) StreamChatCompletion(ctx context.Context, req *UnifiedRequest) (<-chan StreamChunk, error) {
	body, err := json.Marshal(toGeminiRequest(req))
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/models/%s:streamGenerateContent?alt=sse", geminiBaseURL, req.Model)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	// Never put the key in the URL: network errors include the URL, and those
	// end up in logs and audit entries.
	httpReq.Header.Set("x-goog-api-key", g.apiKey)

	resp, err := g.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		defer func() { _ = resp.Body.Close() }()
		respBody, _ := io.ReadAll(resp.Body)
		return nil, parseGeminiError(resp.StatusCode, respBody)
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

			var gResp geminiResponse
			if err := json.Unmarshal([]byte(data), &gResp); err != nil {
				sendChunk(ctx, out, StreamChunk{Err: err})
				return
			}
			if len(gResp.Candidates) == 0 {
				continue
			}

			var content strings.Builder
			for _, p := range gResp.Candidates[0].Content.Parts {
				content.WriteString(p.Text)
			}

			chunk := StreamChunk{Content: content.String()}

			if gResp.Candidates[0].FinishReason != "" {
				chunk.Done = true
				chunk.FinishReason = openAIFinishReason(gResp.Candidates[0].FinishReason)
				chunk.Usage = &TokenUsage{
					PromptTokens:     gResp.UsageMetadata.PromptTokenCount,
					CompletionTokens: gResp.UsageMetadata.CandidatesTokenCount,
					TotalTokens:      gResp.UsageMetadata.TotalTokenCount,
				}
			}
			if !sendChunk(ctx, out, chunk) {
				return
			}
		}

		if err := scanner.Err(); err != nil {
			sendChunk(ctx, out, StreamChunk{Err: err})
		}
	}()

	return out, nil
}

// --- cost ---

func (g *GeminiProvider) CalculateCost(_ string, usage TokenUsage) float64 {
	const inputPricePerMillion = 0.075
	const outputPricePerMillion = 0.30

	inputCost := float64(usage.PromptTokens) / 1_000_000 * inputPricePerMillion
	outputCost := float64(usage.CompletionTokens) / 1_000_000 * outputPricePerMillion
	return inputCost + outputCost
}
