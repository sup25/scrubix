package pii

// RedactionResult holds the cleaned text and a map of what was found
type RedactionResult struct {
	CleanedText    string
	RedactedFields map[string]int // e.g. {"email": 2, "phone": 1}
	RuleIDs        map[string]string
	WasRedacted    bool
}

func Redact(text string, patterns []Pattern) RedactionResult {
	result := RedactionResult{
		CleanedText:    text,
		RedactedFields: make(map[string]int),
		RuleIDs:        make(map[string]string),
	}

	for _, p := range patterns {
		matches := p.Regex.FindAllString(result.CleanedText, -1)
		if len(matches) > 0 {
			result.RedactedFields[p.Name] += len(matches)
			// Literal: a "$" in a team's replacement text is not a capture reference.
			result.CleanedText = p.Regex.ReplaceAllLiteralString(result.CleanedText, p.Replace)
			result.WasRedacted = true
			if p.RuleID != "" {
				result.RuleIDs[p.Name] = p.RuleID
			}
		}
	}

	return result
}
