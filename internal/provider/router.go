package provider

import (
	"fmt"
	"strings"
)

type Router struct {
	registry *Registry
}

func NewRouter(registry *Registry) *Router {
	return &Router{registry: registry}
}

// Route picks the right provider based on the model name
// gemini-1.5-flash → "gemini"
// openai/gpt-oss-20b → "groq" (OpenAI's open models, hosted by Groq)
// gpt-4o           → "openai"  (later)
// claude-3-5-sonnet → "anthropic" (later)
func (r *Router) Route(model string) (Provider, error) {
	model = strings.ToLower(model)

	switch {
	case strings.HasPrefix(model, "gemini"):
		return r.registry.Get("gemini")
	case strings.HasPrefix(model, "gpt"):
		return r.registry.Get("openai")
	case strings.HasPrefix(model, "claude"):
		return r.registry.Get("anthropic")
	case strings.HasPrefix(model, "llama"), strings.HasPrefix(model, "mixtral"), strings.HasPrefix(model, "groq"),
		strings.HasPrefix(model, "openai/gpt-oss"):
		return r.registry.Get("groq")
	default:
		return nil, fmt.Errorf("no provider found for model %q", model)
	}
}
