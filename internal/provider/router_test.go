package provider

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRoute_EverySupportedModelReachesItsProvider(t *testing.T) {
	registry := NewRegistry()
	registry.Register(NewGroqProvider(""))
	registry.Register(NewGeminiProvider(""))
	router := NewRouter(registry)

	for _, m := range SupportedModels() {
		p, err := router.Route(m.ID)
		require.NoError(t, err, m.ID)
		assert.Equal(t, m.Provider, p.Name(), m.ID)
	}
}

func TestGroqCalculateCost_DependsOnModel(t *testing.T) {
	g := NewGroqProvider("")
	usage := TokenUsage{PromptTokens: 1_000_000, CompletionTokens: 1_000_000}

	assert.InDelta(t, 0.53, g.CalculateCost("openai/gpt-oss-20b", usage), 1e-9)
	assert.InDelta(t, 1.04, g.CalculateCost("openai/gpt-oss-120b", usage), 1e-9)
}

func TestResolveModel(t *testing.T) {
	assert.Equal(t, "openai/gpt-oss-120b", ResolveModel("llama-3.3-70b-versatile"))
	assert.Equal(t, "openai/gpt-oss-20b", ResolveModel("llama-3.1-8b-instant"))
	assert.Equal(t, "gemini-x", ResolveModel("gemini-x"))
}

func TestToGroqRequest_ReasoningEffort(t *testing.T) {
	tests := []struct {
		name string
		req  UnifiedRequest
		want string
	}{
		{"small limit", UnifiedRequest{Model: "openai/gpt-oss-20b", MaxTokens: 50}, "low"},
		{"large limit", UnifiedRequest{Model: "openai/gpt-oss-20b", MaxTokens: 1024}, ""},
		{"no limit", UnifiedRequest{Model: "openai/gpt-oss-20b"}, ""},
		{"client's choice wins", UnifiedRequest{Model: "openai/gpt-oss-20b", MaxTokens: 50, ReasoningEffort: "high"}, "high"},
		{"other models", UnifiedRequest{Model: "llama-x", MaxTokens: 50}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, toGroqRequest(&tt.req).ReasoningEffort)
		})
	}
}
