package proxy

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sup25/scrubix/internal/provider"
)

// streamMeta is what the client-facing chunks need beyond the provider's output.
type streamMeta struct {
	id           string
	model        string
	includeUsage bool // the client sent stream_options.include_usage
}

// StreamToClient reads from the provider's chunk channel and writes them as
// OpenAI chat.completion.chunk events directly to the HTTP response. The error
// is non-nil if the provider failed partway through; a client disconnecting is
// not an error.
func StreamToClient(c *gin.Context, chunks <-chan provider.StreamChunk, meta streamMeta) (*provider.TokenUsage, error) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	clientGone := c.Request.Context().Done()
	w := c.Writer
	created := time.Now().Unix()

	send := func(choices []gin.H, extra gin.H) {
		event := gin.H{
			"id":      meta.id,
			"object":  "chat.completion.chunk",
			"created": created,
			"model":   meta.model,
			"choices": choices,
		}
		for k, v := range extra {
			event[k] = v
		}
		writeSSE(w, event)
	}

	var finalUsage *provider.TokenUsage
	var finishReason string
	done, sentRole := false, false

	for {
		select {
		case <-clientGone:
			// client disconnected early
			return finalUsage, nil

		case chunk, ok := <-chunks:
			if !ok {
				// channel closed — stream finished
				if done {
					if finishReason == "" {
						finishReason = "stop"
					}
					send([]gin.H{{"index": 0, "delta": gin.H{}, "finish_reason": finishReason}}, nil)
				}
				if meta.includeUsage && finalUsage != nil {
					send([]gin.H{}, gin.H{"usage": finalUsage})
				}
				_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
				w.Flush()
				return finalUsage, nil
			}

			if chunk.Usage != nil {
				finalUsage = chunk.Usage
			}

			if chunk.Err != nil {
				if c.Request.Context().Err() != nil {
					// the disconnect itself aborted the provider call
					return finalUsage, nil
				}
				_, message := providerErrorStatus(chunk.Err)
				writeSSE(w, gin.H{"error": gin.H{"message": message, "type": "upstream_error"}})
				return finalUsage, chunk.Err
			}

			// The finish reason goes out once the channel closes, so it is
			// always last even if a provider reports it on several chunks.
			if chunk.Done {
				done = true
				finishReason = chunk.FinishReason
			}

			if chunk.Content == "" {
				continue
			}
			delta := gin.H{"content": chunk.Content}
			if !sentRole {
				delta["role"] = "assistant"
				sentRole = true
			}
			// a broken client connection here has nothing actionable to do;
			// the next clientGone check ends the loop.
			send([]gin.H{{"index": 0, "delta": delta, "finish_reason": nil}}, nil)
		}
	}
}

// writeSSE sends payload as one JSON server-sent event.
func writeSSE(w gin.ResponseWriter, payload gin.H) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("failed to encode stream event: %v", err)
		return
	}
	_, _ = fmt.Fprintf(w, "data: %s\n\n", data)
	w.Flush()
}
