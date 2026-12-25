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

func TestRedact_APIKeysWithUnderscores(t *testing.T) {
	for _, key := range []string{
		"sk-proj-AbCdEfGhIjKl_MnOpQrStUvWx12345678",
		"sk-ant-api03-AbCdEfGh_IjKlMnOp-QrStUv",
	} {
		result := Redact("key "+key+" end", BuiltinPatterns)
		assert.Equal(t, "key [API_KEY_REDACTED] end", result.CleanedText)
	}
}

func TestRedact_PhoneFormats(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
		count int
	}{
		{"two in a row", "415-555-0132 415-555-0133", "[PHONE_REDACTED] [PHONE_REDACTED]", 2},
		{"two bare in a row", "4155550132 4155550133", "[PHONE_REDACTED] [PHONE_REDACTED]", 2},
		{"bare ten digits", "call 4155550132.", "call [PHONE_REDACTED].", 1},
		{"country code", "call +1 415-555-0132 now", "call [PHONE_REDACTED] now", 1},
		{"country code at start", "+44 415 555 0132", "[PHONE_REDACTED]", 1},
		{"E.164", "call +14155550132 now", "call [PHONE_REDACTED] now", 1},
		{"country code then bare", "+1 4155550132", "[PHONE_REDACTED]", 1},
		{"parentheses", "call (415) 555-0132 now", "call [PHONE_REDACTED] now", 1},
		{"country code and parentheses", "+1 (415) 555-0132", "[PHONE_REDACTED]", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Redact(tt.input, BuiltinPatterns)
			assert.Equal(t, tt.want, result.CleanedText)
			assert.Equal(t, map[string]int{"phone": tt.count}, result.RedactedFields)
		})
	}
}

// Digit runs that merely look phone-ish must survive.
func TestRedact_PhoneFalsePositives(t *testing.T) {
	for _, text := range []string{
		"unix time 1766570400",
		"order 0123456789",
		"invoice 41555501321",
		"total 415555013",
		"part 415-555-01325",
	} {
		result := Redact(text, BuiltinPatterns)
		assert.Equal(t, text, result.CleanedText)
	}
}

func TestRedact_CardsAreNotMistakenForPhones(t *testing.T) {
	for _, card := range []string{
		"4242 4242 4242 4242",
		"4242-4242-4242-4242",
		"4242424242424242",
		"3782 822463 10005",
		"378282246310005",
	} {
		result := Redact("card "+card+" ok", BuiltinPatterns)
		assert.Equal(t, "card [CREDIT_CARD_REDACTED] ok", result.CleanedText)
	}

	result := Redact("4242 4242 4242 4242 415-555-0132", BuiltinPatterns)
	assert.Equal(t, "[CREDIT_CARD_REDACTED] [PHONE_REDACTED]", result.CleanedText)
}

// The card pattern is a loose digit run, so it used to swallow most of two
// adjacent SSNs and leave the last four digits behind.
func TestRedact_AdjacentSSNs(t *testing.T) {
	result := Redact("123-45-6789 987-65-4321", BuiltinPatterns)
	assert.Equal(t, "[SSN_REDACTED] [SSN_REDACTED]", result.CleanedText)
	assert.Equal(t, map[string]int{"ssn": 2}, result.RedactedFields)
}

func TestRedact_ReplacementIsLiteral(t *testing.T) {
	custom := Pattern{
		Name:    "price_code",
		Regex:   regexp.MustCompile(`PC-(\d+)`),
		Replace: "[$1 $name ${1} $$]",
	}
	result := Redact("code PC-123 here", []Pattern{custom})
	assert.Equal(t, "code [$1 $name ${1} $$] here", result.CleanedText)
}
