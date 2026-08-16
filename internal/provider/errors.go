package provider

import "fmt"

// ProviderError wraps an error returned by an upstream LLM provider (Groq,
// OpenAI, etc.) along with the HTTP status code that provider returned.
// This lets the proxy handler forward the real status (e.g. 429 for rate
// limits, 401 for bad credentials) instead of flattening every provider
// failure into a generic 500.
type ProviderError struct {
	Provider   string // e.g. "groq"
	StatusCode int    // the upstream provider's HTTP status code
	Message    string // human-readable message, ideally parsed from the provider's error body
}

func (e *ProviderError) Error() string {
	return fmt.Sprintf("%s error %d: %s", e.Provider, e.StatusCode, e.Message)
}
