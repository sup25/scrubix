package provider

import "context"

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

type UnifiedRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	System      string    `json:"system,omitempty"`
	Temperature float32   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Stream      bool      `json:"stream,omitempty"`

	// ReasoningEffort is the client's choice, or empty for the default.
	// Only Groq uses it.
	ReasoningEffort string `json:"reasoning_effort,omitempty"`
}

type TokenUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type UnifiedResponse struct {
	ID           string     `json:"id"`
	Model        string     `json:"model"`
	Content      string     `json:"content"`
	FinishReason string     `json:"finish_reason"`
	Usage        TokenUsage `json:"usage"`
}

type StreamChunk struct {
	Content string
	Done    bool
	Usage   *TokenUsage
	Err     error

	// FinishReason is set along with Done, in OpenAI's vocabulary
	// ("stop", "length", "content_filter", ...).
	FinishReason string
}

// sendChunk delivers chunk unless ctx ends first, and reports whether it was
// delivered. Provider stream goroutines must send through it: a plain channel
// send blocks forever once the client disconnects and nobody is reading.
func sendChunk(ctx context.Context, out chan<- StreamChunk, chunk StreamChunk) bool {
	select {
	case out <- chunk:
		return true
	case <-ctx.Done():
		return false
	}
}

type Provider interface {
	Name() string
	ChatCompletion(ctx context.Context, req *UnifiedRequest) (*UnifiedResponse, error)
	StreamChatCompletion(ctx context.Context, req *UnifiedRequest) (<-chan StreamChunk, error)
	CalculateCost(model string, usage TokenUsage) float64
}
