package redaction_rules

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/sup25/scrubix/internal/provider"
)

func TestExtractPattern(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{"plain", `EMP-\d{4}`, `EMP-\d{4}`},
		{"code fence with language tag", "```regex\nEMP-\\d{4}\n```", `EMP-\d{4}`},
		{"plain code fence", "```\nEMP-\\d{4}\n```", `EMP-\d{4}`},
		{"backtick wrapped", "`EMP-\\d{4}`", `EMP-\d{4}`},
		{"quoted", `"EMP-\d{4}"`, `EMP-\d{4}`},
		{"surrounding whitespace", "  EMP-\\d{4}  \n", `EMP-\d{4}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, extractPattern(tt.raw))
		})
	}
}

func TestValidateGeneratedPattern(t *testing.T) {
	t.Run("valid pattern matching all examples", func(t *testing.T) {
		compiled, err := validateGeneratedPattern(`EMP-\d{4}`, []string{"EMP-1234", "EMP-5678"})
		require.NoError(t, err)
		assert.True(t, compiled.MatchString("EMP-9999"))
	})

	t.Run("invalid regex syntax", func(t *testing.T) {
		_, err := validateGeneratedPattern(`EMP-(`, []string{"EMP-1234"})
		assert.Error(t, err)
	})

	t.Run("does not match every example", func(t *testing.T) {
		_, err := validateGeneratedPattern(`EMP-\d{4}`, []string{"EMP-1234", "CUST-5678"})
		assert.Error(t, err)
	})

	t.Run("only matches the example on its own", func(t *testing.T) {
		_, err := validateGeneratedPattern(`(^EMP-\d{4}$)`, []string{"EMP-1234"})
		assert.Error(t, err)
	})

	t.Run("matches only part of the example", func(t *testing.T) {
		_, err := validateGeneratedPattern(`\d{4}`, []string{"EMP-1234"})
		assert.Error(t, err)
	})

	t.Run("empty pattern", func(t *testing.T) {
		_, err := validateGeneratedPattern("", []string{"EMP-1234"})
		assert.Error(t, err)
	})
}

// fakeProvider satisfies provider.Provider without any network call, so the
// handler's request/validation/response logic can be tested independently of
// a real Groq call.
type fakeProvider struct {
	content string
	err     error
	// reply, if set, builds the response from the prompt that was sent.
	reply func(prompt string) string
}

func (f *fakeProvider) Name() string { return "fake" }

func (f *fakeProvider) ChatCompletion(_ context.Context, req *provider.UnifiedRequest) (*provider.UnifiedResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.reply != nil {
		return &provider.UnifiedResponse{Content: f.reply(req.Messages[0].Content)}, nil
	}
	return &provider.UnifiedResponse{Content: f.content}, nil
}

func (f *fakeProvider) StreamChatCompletion(_ context.Context, _ *provider.UnifiedRequest) (<-chan provider.StreamChunk, error) {
	return nil, nil
}

func (f *fakeProvider) CalculateCost(_ string, _ provider.TokenUsage) float64 { return 0 }

func newGenerateTestRouter(h *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/v1/redaction-rules/generate", h.GenerateFromExamples)
	return r
}

func postGenerate(t *testing.T, router *gin.Engine, examples []string) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(map[string][]string{"examples": examples})
	require.NoError(t, err)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/redaction-rules/generate", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	return w
}

func TestGenerateFromExamples_Success(t *testing.T) {
	h := &Handler{generator: &fakeProvider{content: "```regex\n" + `EMP-\d{4}` + "\n```"}}
	w := postGenerate(t, newGenerateTestRouter(h), []string{"EMP-1234", "EMP-5678"})

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var resp generateResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, `EMP-\d{4}`, resp.Pattern)
}

func TestGenerateFromExamples_RejectsUnmatchedPattern(t *testing.T) {
	h := &Handler{generator: &fakeProvider{content: `EMP-\d{4}`}}
	w := postGenerate(t, newGenerateTestRouter(h), []string{"EMP-1234", "CUST-5678"})

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestGenerateFromExamples_RejectsInvalidRegex(t *testing.T) {
	h := &Handler{generator: &fakeProvider{content: `EMP-(`}}
	w := postGenerate(t, newGenerateTestRouter(h), []string{"EMP-1234", "EMP-5678"})

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestGenerateFromExamples_ProviderErrorReturnsBadGateway(t *testing.T) {
	h := &Handler{generator: &fakeProvider{err: assert.AnError}}
	w := postGenerate(t, newGenerateTestRouter(h), []string{"EMP-1234", "EMP-5678"})

	assert.Equal(t, http.StatusBadGateway, w.Code)
}

func TestGenerateFromExamples_NilGeneratorReturnsUnavailable(t *testing.T) {
	h := &Handler{generator: nil}
	w := postGenerate(t, newGenerateTestRouter(h), []string{"EMP-1234", "EMP-5678"})

	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}

func TestGenerateFromExamples_RequiresAtLeastTwoExamples(t *testing.T) {
	h := &Handler{generator: &fakeProvider{content: `EMP-\d{4}`}}
	w := postGenerate(t, newGenerateTestRouter(h), []string{"EMP-1234"})

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGenerateFromExamples_SendsOnlyMaskedExamples(t *testing.T) {
	var prompt string
	masked := regexp.MustCompile(`- "([A-Z]{8})-(\d{8})"`)
	h := &Handler{generator: &fakeProvider{reply: func(p string) string {
		prompt = p
		m := masked.FindStringSubmatch(p)
		if m == nil {
			return ""
		}
		return m[1] + `-\d{8}`
	}}}
	w := postGenerate(t, newGenerateTestRouter(h), []string{"CUSTOMER-83920174", "CUSTOMER-55610382"})

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var resp generateResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, `CUSTOMER-\d{8}`, resp.Pattern, "the real shared word is restored")

	for _, secret := range []string{"CUSTOMER", "83920174", "55610382"} {
		assert.NotContains(t, prompt, secret)
	}
}

func TestUnanchor(t *testing.T) {
	word, symbol := []string{"EMP-1234"}, []string{"#1234#"}
	tests := []struct {
		name, pattern, want string
		examples            []string
	}{
		{"both ends", `^EMP-\d{4}$`, `\bEMP-\d{4}\b`, word},
		{"no word boundary next to symbols", `^#\d{4}#$`, `#\d{4}#`, symbol},
		{"after flags", `(?i)^emp-\d{4}`, `(?i)\bemp-\d{4}`, word},
		{"text anchors", `\AEMP-\d{4}\z`, `\bEMP-\d{4}\b`, word},
		{"escaped dollar is literal", `EMP-\d{4}\$`, `EMP-\d{4}\$`, word},
		{"escaped backslash then anchor", `EMP\\$`, `EMP\\\b`, word},
		{"unanchored", `EMP-\d{4}`, `EMP-\d{4}`, word},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, unanchor(tt.pattern, tt.examples))
		})
	}
}

func TestGenerateFromExamples_AnchoredPatternWorksInSentences(t *testing.T) {
	h := &Handler{generator: &fakeProvider{content: `^\d{1,3} [A-Za-z]+ Street$`}}
	w := postGenerate(t, newGenerateTestRouter(h), []string{"12 Maple Street", "480 Oakwood Street"})

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var resp generateResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "I live at [X].",
		regexp.MustCompile(resp.Pattern).ReplaceAllLiteralString("I live at 12 Maple Street.", "[X]"))
}
