package redaction_rules

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
}

func (f *fakeProvider) Name() string { return "fake" }

func (f *fakeProvider) ChatCompletion(_ context.Context, _ *provider.UnifiedRequest) (*provider.UnifiedResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &provider.UnifiedResponse{Content: f.content}, nil
}

func (f *fakeProvider) StreamChatCompletion(_ context.Context, _ *provider.UnifiedRequest) (<-chan provider.StreamChunk, error) {
	return nil, nil
}

func (f *fakeProvider) CalculateCost(_ provider.TokenUsage) float64 { return 0 }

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
