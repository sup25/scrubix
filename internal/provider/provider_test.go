package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testKey = "test-secret-key"

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// clientFor sends every request to an httptest server running handler,
// whatever host the provider asked for.
func clientFor(t *testing.T, handler http.HandlerFunc) *http.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	target, err := url.Parse(srv.URL)
	require.NoError(t, err)

	return &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		r = r.Clone(r.Context())
		r.URL.Scheme, r.URL.Host = target.Scheme, target.Host
		return http.DefaultTransport.RoundTrip(r)
	})}
}

func newGroq(client *http.Client) *GroqProvider {
	return &GroqProvider{apiKey: testKey, client: client}
}

func newGemini(client *http.Client) *GeminiProvider {
	return &GeminiProvider{apiKey: testKey, client: client}
}

func streamReq(model string) *UnifiedRequest {
	return &UnifiedRequest{Model: model, Messages: []Message{{Role: RoleUser, Content: "hi"}}, Stream: true}
}

type streamResult struct {
	content string
	usage   *TokenUsage
	err     error
	finish  string
}

func collect(t *testing.T, chunks <-chan StreamChunk) streamResult {
	t.Helper()
	var res streamResult
	timeout := time.After(5 * time.Second)
	for {
		select {
		case chunk, ok := <-chunks:
			if !ok {
				return res
			}
			res.content += chunk.Content
			if chunk.Usage != nil {
				res.usage = chunk.Usage
			}
			if chunk.Done {
				res.finish = chunk.FinishReason
			}
			if chunk.Err != nil {
				res.err = chunk.Err
			}
		case <-timeout:
			t.Fatal("stream never finished")
		}
	}
}

func groqStream(t *testing.T, body string) streamResult {
	t.Helper()
	g := newGroq(clientFor(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, body)
	}))
	chunks, err := g.StreamChatCompletion(context.Background(), streamReq("llama-x"))
	require.NoError(t, err)
	return collect(t, chunks)
}

const groqHello = `data: {"choices":[{"delta":{"content":"hello"}}]}` + "\n\n"

// --- credentials ---

func TestGemini_SendsKeyInHeaderNotURL(t *testing.T) {
	var gotURL, gotKey string
	g := newGemini(clientFor(t, func(w http.ResponseWriter, r *http.Request) {
		gotURL, gotKey = r.URL.String(), r.Header.Get("x-goog-api-key")
		_, _ = io.WriteString(w, `{"candidates":[{"content":{"parts":[{"text":"ok"}]},"finishReason":"STOP"}]}`)
	}))

	_, err := g.ChatCompletion(context.Background(), streamReq("gemini-x"))
	require.NoError(t, err)
	assert.Equal(t, testKey, gotKey)
	assert.NotContains(t, gotURL, testKey)

	gotURL, gotKey = "", ""
	chunks, err := g.StreamChatCompletion(context.Background(), streamReq("gemini-x"))
	require.NoError(t, err)
	collect(t, chunks)
	assert.Equal(t, testKey, gotKey)
	assert.NotContains(t, gotURL, testKey)
	assert.Contains(t, gotURL, "alt=sse")
}

func TestGemini_NetworkErrorDoesNotContainKey(t *testing.T) {
	g := newGemini(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, errors.New("connection refused")
	})})

	_, err := g.ChatCompletion(context.Background(), streamReq("gemini-x"))
	require.Error(t, err)
	assert.NotContains(t, err.Error(), testKey)

	_, err = g.StreamChatCompletion(context.Background(), streamReq("gemini-x"))
	require.Error(t, err)
	assert.NotContains(t, err.Error(), testKey)
}

// --- upstream errors ---

func TestGemini_UpstreamErrorsAreProviderErrors(t *testing.T) {
	tests := []struct {
		name        string
		status      int
		body        string
		wantMessage string
	}{
		{"rate limited", 429, `{"error":{"code":429,"message":"Quota exceeded","status":"RESOURCE_EXHAUSTED"}}`, "Quota exceeded"},
		{"unauthorized", 401, `{"error":{"code":401,"message":"Bad credentials"}}`, "Bad credentials"},
		{"unexpected body", 503, `upstream down`, "upstream down"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := newGemini(clientFor(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			}))
			want := &ProviderError{Provider: "gemini", StatusCode: tt.status, Message: tt.wantMessage}

			_, chatErr := g.ChatCompletion(context.Background(), streamReq("gemini-x"))
			_, streamErr := g.StreamChatCompletion(context.Background(), streamReq("gemini-x"))
			for _, err := range []error{chatErr, streamErr} {
				var pErr *ProviderError
				require.ErrorAs(t, err, &pErr)
				assert.Equal(t, want, pErr)
			}
		})
	}
}

// --- Groq stream usage ---

func TestGroqStream_RequestsUsage(t *testing.T) {
	bodies := make(chan map[string]any, 2)
	g := newGroq(clientFor(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		bodies <- body
		if body["stream"] == true {
			_, _ = io.WriteString(w, "data: [DONE]\n\n")
			return
		}
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"ok"}}]}`)
	}))

	chunks, err := g.StreamChatCompletion(context.Background(), streamReq("llama-x"))
	require.NoError(t, err)
	collect(t, chunks)
	assert.Equal(t, map[string]any{"include_usage": true}, (<-bodies)["stream_options"])

	// stream_options is only valid alongside stream: true.
	req := streamReq("llama-x")
	req.Stream = false
	_, err = g.ChatCompletion(context.Background(), req)
	require.NoError(t, err)
	assert.NotContains(t, <-bodies, "stream_options")
}

func TestGroqStream_ReportsUsage(t *testing.T) {
	const usage = `{"prompt_tokens":11,"completion_tokens":7,"total_tokens":18}`
	tests := []struct {
		name  string
		final string
	}{
		{"x_groq on the finishing chunk", `{"choices":[{"delta":{},"finish_reason":"stop"}],"x_groq":{"usage":` + usage + `}}`},
		{"x_groq with empty choices", `{"choices":[],"x_groq":{"usage":` + usage + `}}`},
		{"top level with empty choices", `{"choices":[],"usage":` + usage + `}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := groqStream(t, groqHello+"data: "+tt.final+"\n\ndata: [DONE]\n\n")
			require.NoError(t, res.err)
			assert.Equal(t, "hello", res.content)
			assert.Equal(t, &TokenUsage{PromptTokens: 11, CompletionTokens: 7, TotalTokens: 18}, res.usage)
		})
	}
}

// --- finish reasons ---

func TestGroqStream_ReportsFinishReason(t *testing.T) {
	res := groqStream(t, groqHello+`data: {"choices":[{"delta":{},"finish_reason":"length"}]}`+"\n\ndata: [DONE]\n\n")
	require.NoError(t, res.err)
	assert.Equal(t, "length", res.finish)
}

func TestGeminiStream_TranslatesFinishReason(t *testing.T) {
	for gemini, want := range map[string]string{
		"STOP": "stop", "MAX_TOKENS": "length", "SAFETY": "content_filter", "RECITATION": "content_filter", "OTHER": "stop",
	} {
		g := newGemini(clientFor(t, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprintf(w, "data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"x\"}]},\"finishReason\":%q}]}\n\n", gemini)
		}))
		chunks, err := g.StreamChatCompletion(context.Background(), streamReq("gemini-x"))
		require.NoError(t, err)
		assert.Equal(t, want, collect(t, chunks).finish, gemini)
	}
}

// --- streams that fail partway ---

func TestStream_BrokenConnectionIsReported(t *testing.T) {
	abortAfter := func(line string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, line)
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler)
		}
	}

	t.Run("groq", func(t *testing.T) {
		chunks, err := newGroq(clientFor(t, abortAfter(groqHello))).
			StreamChatCompletion(context.Background(), streamReq("llama-x"))
		require.NoError(t, err)
		res := collect(t, chunks)
		assert.Equal(t, "hello", res.content)
		assert.Error(t, res.err)
	})

	t.Run("gemini", func(t *testing.T) {
		line := `data: {"candidates":[{"content":{"parts":[{"text":"hello"}]}}]}` + "\n\n"
		chunks, err := newGemini(clientFor(t, abortAfter(line))).
			StreamChatCompletion(context.Background(), streamReq("gemini-x"))
		require.NoError(t, err)
		res := collect(t, chunks)
		assert.Equal(t, "hello", res.content)
		assert.Error(t, res.err)
	})
}

func TestGroqStream_EndingWithoutDoneIsAnError(t *testing.T) {
	assert.ErrorIs(t, groqStream(t, groqHello).err, io.ErrUnexpectedEOF)
}

func TestGroqStream_InStreamErrorIsReported(t *testing.T) {
	for _, line := range []string{
		`{"choices":[],"x_groq":{"error":"over capacity"}}`,
		`{"error":{"message":"over capacity","type":"server_error"}}`,
	} {
		res := groqStream(t, groqHello+"data: "+line+"\n\ndata: [DONE]\n\n")
		assert.ErrorContains(t, res.err, "over capacity")
	}
}

// --- client disconnects ---

// Once the context is cancelled and nobody is reading, the provider goroutine
// must exit, which closes the channel. If it were still parked on a send, the
// late read below would receive a chunk instead.
func TestStream_GoroutineExitsWhenClientDisconnects(t *testing.T) {
	flood := func(line string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			for r.Context().Err() == nil {
				if _, err := fmt.Fprintf(w, "data: %s\n\n", line); err != nil {
					return
				}
				w.(http.Flusher).Flush()
				time.Sleep(time.Millisecond)
			}
		}
	}

	tests := []struct {
		name string
		line string
		new  func(*http.Client) Provider
	}{
		{"groq", `{"choices":[{"delta":{"content":"x"}}]}`, func(c *http.Client) Provider { return newGroq(c) }},
		{"gemini", `{"candidates":[{"content":{"parts":[{"text":"x"}]}}]}`, func(c *http.Client) Provider { return newGemini(c) }},
		{"groq bad json", `{`, func(c *http.Client) Provider { return newGroq(c) }},
		{"gemini bad json", `{`, func(c *http.Client) Provider { return newGemini(c) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			chunks, err := tt.new(clientFor(t, flood(tt.line))).StreamChatCompletion(ctx, streamReq("m"))
			require.NoError(t, err)

			time.Sleep(100 * time.Millisecond) // let it park on the send
			cancel()
			time.Sleep(100 * time.Millisecond)

			select {
			case _, ok := <-chunks:
				assert.False(t, ok, "goroutine was still blocked sending a chunk")
			case <-time.After(5 * time.Second):
				t.Fatal("channel never closed")
			}
		})
	}
}
