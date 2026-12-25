package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/sup25/scrubix/internal/audit"
	db "github.com/sup25/scrubix/internal/db/generated"
	"github.com/sup25/scrubix/internal/pii"
	"github.com/sup25/scrubix/internal/provider"
)

const testTeamID = "11111111-1111-1111-1111-111111111111"

// fakeDB answers the custom-rules query; any other DBTX method panics.
type fakeDB struct {
	db.DBTX
	err   error
	rules []db.GetEnabledRedactionRulesRow
}

func (f *fakeDB) Query(context.Context, string, ...interface{}) (pgx.Rows, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &fakeRows{rules: f.rules}, nil
}

type fakeRows struct {
	pgx.Rows
	rules []db.GetEnabledRedactionRulesRow
	next  int
}

func (r *fakeRows) Close()     {}
func (r *fakeRows) Err() error { return nil }
func (r *fakeRows) Next() bool { r.next++; return r.next <= len(r.rules) }
func (r *fakeRows) Scan(dest ...any) error {
	row := r.rules[r.next-1]
	*dest[0].(*pgtype.UUID) = row.ID
	*dest[1].(*string) = row.Name
	*dest[2].(*string) = row.Pattern
	*dest[3].(*string) = row.Replacement
	return nil
}

type fakeAuditLogger chan audit.LogEntry

func (f fakeAuditLogger) Log(_ context.Context, entry audit.LogEntry) error {
	f <- entry
	return nil
}

// fakeProvider registers as "groq" so llama-* models route to it.
type fakeProvider struct {
	requests []*provider.UnifiedRequest
	chunks   []provider.StreamChunk
}

func (f *fakeProvider) Name() string { return "groq" }

func (f *fakeProvider) ChatCompletion(_ context.Context, req *provider.UnifiedRequest) (*provider.UnifiedResponse, error) {
	f.requests = append(f.requests, req)
	return &provider.UnifiedResponse{Content: "ok"}, nil
}

func (f *fakeProvider) StreamChatCompletion(_ context.Context, req *provider.UnifiedRequest) (<-chan provider.StreamChunk, error) {
	f.requests = append(f.requests, req)
	out := make(chan provider.StreamChunk, len(f.chunks))
	for _, c := range f.chunks {
		out <- c
	}
	close(out)
	return out, nil
}

func (f *fakeProvider) CalculateCost(_ string, u provider.TokenUsage) float64 {
	return float64(u.TotalTokens)
}

func post(p *fakeProvider, database *fakeDB, teamID, body string) (*httptest.ResponseRecorder, fakeAuditLogger) {
	gin.SetMode(gin.TestMode)
	registry := provider.NewRegistry()
	registry.Register(p)
	entries := make(fakeAuditLogger, 1)
	h := &Handler{
		router:  provider.NewRouter(registry),
		scanner: pii.NewScanner(),
		logger:  entries,
		queries: db.New(database),
	}

	r := gin.New()
	r.POST("/", func(c *gin.Context) { c.Set("team_id", teamID) }, h.ChatCompletions)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	return w, entries
}

func awaitEntry(t *testing.T, entries fakeAuditLogger) audit.LogEntry {
	t.Helper()
	select {
	case e := <-entries:
		return e
	case <-time.After(5 * time.Second):
		t.Fatal("no audit entry was logged")
		return audit.LogEntry{}
	}
}

const chatBody = `{"model":"llama-x","messages":[{"role":"user","content":"id EMP-1234"}]}`
const streamBody = `{"model":"llama-x","stream":true,"messages":[{"role":"user","content":"hi"}]}`

// --- custom rules must never be skipped silently ---

func TestChatCompletions_AppliesCustomRules(t *testing.T) {
	p := &fakeProvider{}
	database := &fakeDB{rules: []db.GetEnabledRedactionRulesRow{{Name: "emp", Pattern: `EMP-\d+`, Replacement: "[EMP]"}}}
	w, _ := post(p, database, testTeamID, chatBody)

	require.Equal(t, http.StatusOK, w.Code)
	require.Len(t, p.requests, 1)
	assert.Equal(t, "id [EMP]", p.requests[0].Messages[0].Content)
}

func TestChatCompletions_RefusesWhenCustomRulesCannotBeApplied(t *testing.T) {
	tests := []struct {
		name     string
		database *fakeDB
		teamID   string
	}{
		{"database error", &fakeDB{err: errors.New("db-internal-detail")}, testTeamID},
		{"bad team id", &fakeDB{}, "not-a-uuid"},
		{"rule does not compile", &fakeDB{rules: []db.GetEnabledRedactionRulesRow{{Name: "bad", Pattern: `EMP-(`}}}, testTeamID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &fakeProvider{}
			w, _ := post(p, tt.database, tt.teamID, chatBody)

			assert.Equal(t, http.StatusServiceUnavailable, w.Code)
			assert.Empty(t, p.requests, "request must not reach the provider")
			assert.NotContains(t, w.Body.String(), "db-internal-detail")
		})
	}
}

// --- streaming ---

// events returns the payload of each SSE data line.
func events(w *httptest.ResponseRecorder) []string {
	var out []string
	for _, line := range strings.Split(w.Body.String(), "\n") {
		if data, ok := strings.CutPrefix(line, "data: "); ok {
			out = append(out, data)
		}
	}
	return out
}

type openAIChunk struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index        int               `json:"index"`
		Delta        map[string]string `json:"delta"`
		FinishReason *string           `json:"finish_reason"`
	} `json:"choices"`
	Usage *provider.TokenUsage `json:"usage"`
}

// openAIChunks decodes every event before the closing [DONE], checking the
// fields that all chunks share.
func openAIChunks(t *testing.T, w *httptest.ResponseRecorder) []openAIChunk {
	t.Helper()
	got := events(w)
	require.NotEmpty(t, got)
	require.Equal(t, "[DONE]", got[len(got)-1])

	chunks := make([]openAIChunk, len(got)-1)
	for i, data := range got[:len(got)-1] {
		require.NoError(t, json.Unmarshal([]byte(data), &chunks[i]), data)
		assert.Equal(t, "chat.completion.chunk", chunks[i].Object)
		assert.Equal(t, "llama-x", chunks[i].Model)
		assert.NotEmpty(t, chunks[i].ID)
		assert.Equal(t, chunks[0].ID, chunks[i].ID)
		assert.NotZero(t, chunks[i].Created)
		assert.NotNil(t, chunks[i].Choices, "choices must be an array, never null")
	}
	return chunks
}

func TestStream_OpenAIFormat(t *testing.T) {
	usage := &provider.TokenUsage{PromptTokens: 11, CompletionTokens: 7, TotalTokens: 18}
	p := &fakeProvider{chunks: []provider.StreamChunk{
		{Content: "hel"},
		{Content: "lo", Done: true, FinishReason: "length", Usage: usage},
	}}

	w, _ := post(p, &fakeDB{}, testTeamID, streamBody)
	chunks := openAIChunks(t, w)
	require.Len(t, chunks, 3)
	require.Len(t, chunks[0].Choices, 1)
	assert.Equal(t, map[string]string{"role": "assistant", "content": "hel"}, chunks[0].Choices[0].Delta)
	assert.Nil(t, chunks[0].Choices[0].FinishReason)
	assert.Equal(t, map[string]string{"content": "lo"}, chunks[1].Choices[0].Delta)
	assert.Nil(t, chunks[1].Choices[0].FinishReason)
	assert.Empty(t, chunks[2].Choices[0].Delta)
	require.NotNil(t, chunks[2].Choices[0].FinishReason)
	assert.Equal(t, "length", *chunks[2].Choices[0].FinishReason)
	for _, c := range chunks {
		assert.Nil(t, c.Usage, "usage is only sent when the client asks for it")
	}
	assert.Contains(t, events(w)[0], `"finish_reason":null`)

	withUsage := strings.Replace(streamBody, `"stream":true`, `"stream":true,"stream_options":{"include_usage":true}`, 1)
	w, _ = post(p, &fakeDB{}, testTeamID, withUsage)
	chunks = openAIChunks(t, w)
	require.Len(t, chunks, 4)
	assert.Empty(t, chunks[3].Choices)
	assert.Equal(t, usage, chunks[3].Usage)
}

func TestStream_ContentIsValidJSON(t *testing.T) {
	content := "esc \x1b bell \a nul \x00 quote \" slash \\ newline \n emoji 😀 <b>&"
	p := &fakeProvider{chunks: []provider.StreamChunk{{Content: content}, {Done: true}}}
	w, _ := post(p, &fakeDB{}, testTeamID, streamBody)

	chunks := openAIChunks(t, w)
	require.Len(t, chunks, 2)
	require.Len(t, chunks[0].Choices, 1)
	assert.Equal(t, content, chunks[0].Choices[0].Delta["content"])
	// A provider that completes without giving a reason still ends normally.
	require.NotNil(t, chunks[1].Choices[0].FinishReason)
	assert.Equal(t, "stop", *chunks[1].Choices[0].FinishReason)
}

func TestStream_MidStreamFailure(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantClient string
	}{
		{"provider error", &provider.ProviderError{Provider: "groq", StatusCode: 503, Message: "bad \"quote\"\nline"}, 503, "bad \"quote\"\nline"},
		{"unexpected error stays generic for the client", errors.New("dial tcp 10.0.0.1 \"x\""), 500, "an unexpected error occurred while contacting the provider"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &fakeProvider{chunks: []provider.StreamChunk{
				{Content: "partial", Usage: &provider.TokenUsage{TotalTokens: 5}},
				{Err: tt.err},
			}}
			w, entries := post(p, &fakeDB{}, testTeamID, streamBody)

			got := events(w)
			require.Len(t, got, 2, w.Body.String())
			var chunk map[string]map[string]string
			require.NoError(t, json.Unmarshal([]byte(got[1]), &chunk), got[1])
			assert.Equal(t, map[string]map[string]string{"error": {"message": tt.wantClient, "type": "upstream_error"}}, chunk)

			entry := awaitEntry(t, entries)
			assert.Equal(t, tt.wantStatus, entry.StatusCode)
			assert.Equal(t, tt.err.Error(), entry.ErrorMessage)
			assert.Equal(t, 5, entry.TotalTokens)
		})
	}
}

func TestStream_SuccessIsAuditedWithUsage(t *testing.T) {
	p := &fakeProvider{chunks: []provider.StreamChunk{
		{Content: "hello"},
		{Done: true, Usage: &provider.TokenUsage{PromptTokens: 11, CompletionTokens: 7, TotalTokens: 18}},
	}}
	_, entries := post(p, &fakeDB{}, testTeamID, streamBody)

	entry := awaitEntry(t, entries)
	assert.Equal(t, http.StatusOK, entry.StatusCode)
	assert.Empty(t, entry.ErrorMessage)
	assert.Equal(t, 18, entry.TotalTokens)
	assert.Equal(t, 18.0, entry.CostUSD)
}

func TestChatCompletions_RetiredModelUsesReplacement(t *testing.T) {
	p := &fakeProvider{}
	body := `{"model":"llama-3.1-8b-instant","reasoning_effort":"high","messages":[{"role":"user","content":"hi"}]}`
	w, entries := post(p, &fakeDB{}, testTeamID, body)

	require.Equal(t, http.StatusOK, w.Code)
	require.Len(t, p.requests, 1)
	assert.Equal(t, "openai/gpt-oss-20b", p.requests[0].Model)
	assert.Equal(t, "high", p.requests[0].ReasoningEffort)
	assert.Equal(t, "openai/gpt-oss-20b", awaitEntry(t, entries).Model, "the audit log names the model used")
}
