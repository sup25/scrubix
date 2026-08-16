package proxy

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sup25/scrubix/internal/provider"
)

// StreamToClient reads from the provider's chunk channel
// and writes SSE events directly to the HTTP response
func StreamToClient(c *gin.Context, chunks <-chan provider.StreamChunk) *provider.TokenUsage {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	clientGone := c.Request.Context().Done()
	w := c.Writer

	var finalUsage *provider.TokenUsage

	for {
		select {
		case <-clientGone:
			// client disconnected early
			return finalUsage

		case chunk, ok := <-chunks:
			if !ok {
				// channel closed — stream finished
				_, _ = fmt.Fprintf(w, "data: [DONE]\n\n")
				w.(http.Flusher).Flush()
				return finalUsage
			}

			if chunk.Err != nil {
				_, _ = fmt.Fprintf(w, "data: {\"error\": \"%s\"}\n\n", chunk.Err.Error())
				w.(http.Flusher).Flush()
				return finalUsage
			}

			if chunk.Usage != nil {
				finalUsage = chunk.Usage
			}

			// write SSE event — a broken client connection here has nothing
			// actionable to do; the next clientGone check ends the loop.
			_, _ = fmt.Fprintf(w, "data: {\"content\": %q}\n\n", chunk.Content)
			w.(http.Flusher).Flush()
		}
	}
}
