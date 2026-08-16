package provider

type ModelInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Provider string `json:"provider"`
}

func SupportedModels() []ModelInfo {
	return []ModelInfo{
		{
			ID:       "llama-3.3-70b-versatile",
			Name:     "Llama 3.3 70B Versatile",
			Provider: "groq",
		},
		{
			ID:       "llama-3.1-8b-instant",
			Name:     "Llama 3.1 8B Instant",
			Provider: "groq",
		},
	}
}
