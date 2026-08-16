package pii

// Scanner runs PII detection across all messages in a request
type Scanner struct {
	patterns []Pattern
}

func NewScanner() *Scanner {
	return &Scanner{
		patterns: BuiltinPatterns,
	}
}

// ScanResult holds the cleaned messages and aggregated redaction info
type ScanResult struct {
	CleanedMessages []string
	RedactedFields  map[string]int
	RuleIDs         map[string]string
	WasRedacted     bool
}

func (s *Scanner) ScanMessages(messages []string) ScanResult {
	result := ScanResult{
		RedactedFields: make(map[string]int),
		RuleIDs:        make(map[string]string),
	}

	for _, msg := range messages {
		redacted := Redact(msg, s.patterns)
		result.CleanedMessages = append(result.CleanedMessages, redacted.CleanedText)

		if redacted.WasRedacted {
			result.WasRedacted = true
			for field, count := range redacted.RedactedFields {
				result.RedactedFields[field] += count
			}
			for field, ruleID := range redacted.RuleIDs {
				result.RuleIDs[field] = ruleID
			}
		}
	}

	return result
}

// ScanMessagesWithCustomRules runs builtin patterns plus any team-specific custom rules.
func (s *Scanner) ScanMessagesWithCustomRules(messages []string, extra []Pattern) ScanResult {
	patterns := append(s.patterns, extra...)

	result := ScanResult{
		RedactedFields: make(map[string]int),
		RuleIDs:        make(map[string]string),
	}
	for _, msg := range messages {
		redacted := Redact(msg, patterns)
		result.CleanedMessages = append(result.CleanedMessages, redacted.CleanedText)
		if redacted.WasRedacted {
			result.WasRedacted = true
			for field, count := range redacted.RedactedFields {
				result.RedactedFields[field] += count
			}
			for field, ruleID := range redacted.RuleIDs {
				result.RuleIDs[field] = ruleID
			}
		}
	}
	return result
}
