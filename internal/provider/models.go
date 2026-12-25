package provider

import "strings"

type ModelInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Provider string `json:"provider"`
}

func SupportedModels() []ModelInfo {
	return []ModelInfo{
		{
			ID:       "openai/gpt-oss-120b",
			Name:     "GPT-OSS 120B",
			Provider: "groq",
		},
		{
			ID:       "openai/gpt-oss-20b",
			Name:     "GPT-OSS 20B",
			Provider: "groq",
		},
	}
}

// retiredModels maps models Groq shut down on 2026-08-16 to the replacements it
// recommends, so clients that still send the old names keep working.
var retiredModels = map[string]string{
	"llama-3.3-70b-versatile": "openai/gpt-oss-120b",
	"llama-3.1-8b-instant":    "openai/gpt-oss-20b",
}

// ResolveModel returns the replacement for a retired model, or model unchanged.
func ResolveModel(model string) string {
	if replacement, ok := retiredModels[strings.ToLower(model)]; ok {
		return replacement
	}
	return model
}
