package redaction_rules

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMaskExamples_HidesValuesAndKeepsFormat(t *testing.T) {
	examples := []string{
		"Jonathan.Whitfield@hospital.com, 4242-4242-4242-4242",
		"Margaret.Oyelaran@hospital.com, 5105-1051-0510-5100",
	}
	masked, _ := maskExamples(examples)

	assert.Regexp(t, `^[A-Z][a-z]{7}\.[A-Z][a-z]{8}@[a-z]{8}\.[a-z]{3}, \d{4}-\d{4}-\d{4}-\d{4}$`, masked[0])
	assert.Regexp(t, `^[A-Z][a-z]{7}\.[A-Z][a-z]{7}@[a-z]{8}\.[a-z]{3}, \d{4}-\d{4}-\d{4}-\d{4}$`, masked[1])
	for i, secrets := range [][]string{
		{"Jonathan", "Whitfield", "hospital", "4242-4242"},
		{"Margaret", "Oyelaran", "hospital", "5105-1051"},
	} {
		for _, secret := range secrets {
			assert.NotContains(t, masked[i], secret)
		}
	}
}

func TestMaskExamples_RestoresWordsInEveryExample(t *testing.T) {
	masked, restore := maskExamples([]string{"PATIENT-123456-WARD", "PATIENT-987654-WARD"})

	assert.Equal(t, masked[0][:7], masked[1][:7], "a shared word gets one stand-in")
	pattern := masked[0][:7] + `-\d{6}-` + masked[0][15:]
	assert.Equal(t, `PATIENT-\d{6}-WARD`, restore.Replace(pattern))
}

func TestMaskExamples_LeavesRegexSyntaxAlone(t *testing.T) {
	// "d" and "w" are shared but too short to restore safely.
	_, restore := maskExamples([]string{"d-1-w", "d-2-w"})
	assert.Equal(t, `[a-z]-\d+-\w`, restore.Replace(`[a-z]-\d+-\w`))
}

func TestMaskExamples_HidesNonASCIIText(t *testing.T) {
	masked, _ := maskExamples([]string{"山田-١٢٣", "Žižek-456"})

	assert.Regexp(t, `^éé-[0-9]{3}$`, masked[0])
	assert.Regexp(t, `^é[a-z]é[a-z]{2}-[0-9]{3}$`, masked[1])
}
