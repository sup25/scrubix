package pii

import "regexp"

type Pattern struct {
	Name    string
	Regex   *regexp.Regexp
	Replace string
	RuleID  string
}

// BuiltinPatterns run in order, each on the output of the one before. phone and
// ssn must precede credit_card: that pattern is any run of 13-16 digits, so it
// would otherwise swallow most of two adjacent phone numbers or SSNs and leave
// the last digits in the text.
var BuiltinPatterns = []Pattern{
	{
		Name:    "email",
		Regex:   regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`),
		Replace: "[EMAIL_REDACTED]",
	},
	{
		Name: "phone",
		Regex: regexp.MustCompile(
			`(?:\+\d{1,3}[\s.-]?)?\(\d{3}\)[\s.-]?\d{3}[\s.-]\d{4}\b` + `|` + // (415) 555-0132
				`(?:\+\d{1,3}[\s.-]?|\b)(?:` +
				`\d{3}\)?[\s.-]\d{3}[\s.-]\d{4}` + `|` + // 415-555-0132
				`[2-9]\d{2}[2-9]\d{6}` + // 4155550132, NANP digits only so Unix timestamps don't match
				`)\b`,
		),
		Replace: "[PHONE_REDACTED]",
	},
	{
		Name:    "ssn",
		Regex:   regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`),
		Replace: "[SSN_REDACTED]",
	},
	{
		Name:    "credit_card",
		Regex:   regexp.MustCompile(`\b\d(?:[ -]?\d){12,15}\b`),
		Replace: "[CREDIT_CARD_REDACTED]",
	},
	{
		Name: "api_key",
		Regex: regexp.MustCompile(
			`\b(` +
				`sk-[a-zA-Z0-9_\-]{10,}` + `|` + // OpenAI / Anthropic style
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
