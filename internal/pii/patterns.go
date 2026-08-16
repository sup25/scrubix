package pii

import "regexp"

type Pattern struct {
	Name    string
	Regex   *regexp.Regexp
	Replace string
	RuleID  string
}

var BuiltinPatterns = []Pattern{
	{
		Name:    "email",
		Regex:   regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`),
		Replace: "[EMAIL_REDACTED]",
	},
	{
		Name:    "credit_card",
		Regex:   regexp.MustCompile(`\b(?:\d[ -]?){13,16}\b`),
		Replace: "[CREDIT_CARD_REDACTED]",
	},
	{
		Name:    "phone",
		Regex:   regexp.MustCompile(`\b(\+\d{1,3}[\s.-])?\(?\d{3}\)?[\s.-]\d{3}[\s.-]\d{4}\b`),
		Replace: "[PHONE_REDACTED]",
	},
	{
		Name:    "ssn",
		Regex:   regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`),
		Replace: "[SSN_REDACTED]",
	},
	{
		Name: "api_key",
		Regex: regexp.MustCompile(
			`\b(` +
				`sk-[a-zA-Z0-9\-]{10,}` + `|` + // OpenAI / Anthropic style
				`AIza[0-9A-Za-z\-_]{35}` + `|` + // Google
				`AKIA[0-9A-Z]{16}` + `|` + // AWS Access Key
				`ghp_[a-zA-Z0-9]{36}` + `|` + // GitHub personal
				`gho_[a-zA-Z0-9]{36}` + `|` + // GitHub OAuth
				`sk_live_[a-zA-Z0-9]{24,}` + `|` + // Stripe secret
				`pk_live_[a-zA-Z0-9]{24,}` + `|` + // Stripe public
				`hf_[a-zA-Z0-9]{34,}` + // HuggingFace
				`)\b`,
		),
		Replace: "[API_KEY_REDACTED]",
	},
	{
		Name:    "bearer_token",
		Regex:   regexp.MustCompile(`(?i)bearer\s+[a-zA-Z0-9\-._~+/]{20,}`),
		Replace: "[BEARER_TOKEN_REDACTED]",
	},
}
