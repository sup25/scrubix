package pii

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRedact_BuiltinPatterns(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantField string
		wantClean string
	}{
		{"email", "contact me at foo@bar.com please", "email", "contact me at [EMAIL_REDACTED] please"},
		{"credit_card", "my card is 4242 4242 4242 4242", "credit_card", "my card is [CREDIT_CARD_REDACTED]"},
		{"phone", "call 555-123-4567 now", "phone", "call [PHONE_REDACTED] now"},
		{"ssn", "ssn: 123-45-6789", "ssn", "ssn: [SSN_REDACTED]"},
		{"api_key", "key is sk-abcdefghijklmnopqrst", "api_key", "key is [API_KEY_REDACTED]"},
		{"bearer_token", "Authorization: Bearer abcdefghijklmnopqrstuvwx1234", "bearer_token", "Authorization: [BEARER_TOKEN_REDACTED]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Redact(tt.input, BuiltinPatterns)
			assert.True(t, result.WasRedacted)
			assert.Equal(t, 1, result.RedactedFields[tt.wantField])
			assert.Equal(t, tt.wantClean, result.CleanedText)
		})
	}
}

func TestRedact_NoPII(t *testing.T) {
	result := Redact("just a normal message with no secrets", BuiltinPatterns)
	assert.False(t, result.WasRedacted)
	assert.Empty(t, result.RedactedFields)
}

func TestRedact_CountsMultipleOccurrences(t *testing.T) {
	result := Redact("emails: a@b.com and c@d.com", BuiltinPatterns)
	assert.Equal(t, 2, result.RedactedFields["email"])
}

func TestRedact_CustomRuleTracksRuleID(t *testing.T) {
	custom := Pattern{
		Name:    "employee_id",
		Regex:   regexp.MustCompile(`EMP-\d{4}`),
		Replace: "[EMPLOYEE_ID_REDACTED]",
		RuleID:  "rule-123",
	}

	result := Redact("employee EMP-1234 reported an issue", []Pattern{custom})
	assert.True(t, result.WasRedacted)
	assert.Equal(t, 1, result.RedactedFields["employee_id"])
	assert.Equal(t, "rule-123", result.RuleIDs["employee_id"])
}

func TestScanner_ScanMessages_AggregatesAcrossMessages(t *testing.T) {
	scanner := NewScanner()
	result := scanner.ScanMessages([]string{
		"my email is a@b.com",
		"another email c@d.com and phone 555-123-4567",
	})

	assert.True(t, result.WasRedacted)
	assert.Equal(t, 2, result.RedactedFields["email"])
	assert.Equal(t, 1, result.RedactedFields["phone"])
	assert.Len(t, result.CleanedMessages, 2)
}

func TestScanner_ScanMessagesWithCustomRules_CombinesBuiltinAndCustom(t *testing.T) {
	scanner := NewScanner()
	custom := Pattern{
		Name:    "employee_id",
		Regex:   regexp.MustCompile(`EMP-\d{4}`),
		Replace: "[EMPLOYEE_ID_REDACTED]",
	}

	result := scanner.ScanMessagesWithCustomRules(
		[]string{"contact a@b.com re: EMP-1234"},
		[]Pattern{custom},
	)

	assert.Equal(t, 1, result.RedactedFields["email"])
	assert.Equal(t, 1, result.RedactedFields["employee_id"])
}
