package proxy

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sup25/scrubix/internal/audit"
	db "github.com/sup25/scrubix/internal/db/generated"
	"github.com/sup25/scrubix/internal/pii"
	"github.com/sup25/scrubix/internal/provider"
)

// auditLogger is the part of audit.Logger this handler needs, so tests can
// capture entries without a database.
type auditLogger interface {
	Log(ctx context.Context, entry audit.LogEntry) error
}

type Handler struct {
	router    *provider.Router
	scanner   *pii.Scanner
	logger    auditLogger
	auditRepo *audit.Repository
	queries   *db.Queries
}

func NewHandler(
	router *provider.Router,
	scanner *pii.Scanner,
	logger *audit.Logger,
	auditRepo *audit.Repository,
	pool *pgxpool.Pool,
) *Handler {
	return &Handler{
		router:    router,
		scanner:   scanner,
		logger:    logger,
		auditRepo: auditRepo,
		queries:   db.New(pool),
	}
}

// incomingRequest is the OpenAI-compatible shape clients send
type incomingRequest struct {
	Model       string            `json:"model"`
	Messages    []incomingMessage `json:"messages"`
	Temperature float32           `json:"temperature"`
	MaxTokens   int               `json:"max_tokens"`
	Stream      bool              `json:"stream"`

	ReasoningEffort string `json:"reasoning_effort"`

	StreamOptions struct {
		IncludeUsage bool `json:"include_usage"`
	} `json:"stream_options"`
}

type incomingMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// MaxMessageContentLength caps a single message's character count before it's
// forwarded to a provider. Without this, an oversized message would still get
// PII-scanned and billed for before failing deep inside the provider call once
// its context window is exceeded. 32k chars is a safety margin below typical
// provider context windows (roughly 8k tokens).
const MaxMessageContentLength = 32000

// providerErrorStatus extracts the real upstream HTTP status code and message
// from a provider error, if it's a *provider.ProviderError. Any other error
// (network failure, JSON parsing bug, etc.) falls back to a generic 500 —
// those are genuinely unexpected and shouldn't leak internal detail to clients.
func providerErrorStatus(err error) (statusCode int, message string) {
	var pErr *provider.ProviderError
	if errors.As(err, &pErr) {
		return pErr.StatusCode, pErr.Message
	}
	return http.StatusInternalServerError, "an unexpected error occurred while contacting the provider"
}

// loadCustomPatterns returns the team's enabled redaction rules. It fails if
// any of them can't be loaded or compiled rather than returning a partial set.
func (h *Handler) loadCustomPatterns(ctx context.Context, teamID string) ([]pii.Pattern, error) {
	var teamUUID pgtype.UUID
	if err := teamUUID.Scan(teamID); err != nil {
		return nil, fmt.Errorf("invalid team id: %w", err)
	}

	rules, err := h.queries.GetEnabledRedactionRules(ctx, teamUUID)
	if err != nil {
		return nil, err
	}

	patterns := make([]pii.Pattern, 0, len(rules))
	for _, r := range rules {
		compiled, err := regexp.Compile(r.Pattern)
		if err != nil {
			return nil, fmt.Errorf("rule %q: %w", r.Name, err)
		}
		patterns = append(patterns, pii.Pattern{
			Name:    r.Name,
			Regex:   compiled,
			Replace: r.Replacement,
			RuleID:  r.ID.String(),
		})
	}
	return patterns, nil
}

func (h *Handler) ChatCompletions(c *gin.Context) {
	startTime := time.Now()
	requestID := uuid.New().String()
	// --- 1. parse incoming request ---
	var req incomingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body: " + err.Error()})
		return
	}

	if req.Model == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "model is required"})
		return
	}
	// From here on, responses and audit logs name the model actually used.
	req.Model = provider.ResolveModel(req.Model)
	if len(req.Messages) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "messages cannot be empty"})
		return
	}
	for _, m := range req.Messages {
		if len(m.Content) > MaxMessageContentLength {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": fmt.Sprintf("message content exceeds maximum length of %d characters", MaxMessageContentLength),
			})
			return
		}
	}

	// --- 2. extract team_id from context (set by middleware) ---
	teamID, _ := c.Get("team_id")
	apiKeyID, _ := c.Get("api_key_id")

	// --- 3. extract raw message strings for PII scanning ---
	rawMessages := make([]string, len(req.Messages))
	for i, m := range req.Messages {
		rawMessages[i] = m.Content
	}

	// --- 4. load team's custom redaction rules ---
	// If they can't be applied, refuse the request: forwarding it would send the
	// provider text the team asked to have redacted.
	teamIDStr, _ := teamID.(string)
	extraPatterns, err := h.loadCustomPatterns(c.Request.Context(), teamIDStr)
	if err != nil {
		log.Printf("refusing request: custom redaction rules unavailable: %v", err)
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "custom redaction rules could not be applied, so the request was not forwarded",
		})
		return
	}

	scanResult := h.scanner.ScanMessagesWithCustomRules(rawMessages, extraPatterns)
	// --- 5. rebuild messages with cleaned content ---
	unifiedMessages := make([]provider.Message, len(req.Messages))
	for i, m := range req.Messages {
		unifiedMessages[i] = provider.Message{
			Role:    provider.Role(m.Role),
			Content: scanResult.CleanedMessages[i],
		}
	}

	// --- 6. build unified request ---
	unifiedReq := &provider.UnifiedRequest{
		Model:       req.Model,
		Messages:    unifiedMessages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		Stream:      req.Stream,

		ReasoningEffort: req.ReasoningEffort,
	}

	// --- 7. route to correct provider ---
	p, err := h.router.Route(req.Model)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// --- 8. streaming path ---
	if req.Stream {
		chunks, err := p.StreamChatCompletion(c.Request.Context(), unifiedReq)
		if err != nil {
			statusCode, message := providerErrorStatus(err)
			log.Printf("provider error: %v", err)
			// PASS requestID HERE
			h.logRequest(c, teamID, apiKeyID, requestID, p, req, scanResult, provider.TokenUsage{}, statusCode, startTime, err.Error())
			c.JSON(statusCode, gin.H{"error": message})
			return
		}

		finalUsage, streamErr := StreamToClient(c, chunks, streamMeta{
			id:           "chatcmpl-" + requestID,
			model:        req.Model,
			includeUsage: req.StreamOptions.IncludeUsage,
		})

		// log after stream completes
		usage := provider.TokenUsage{}
		if finalUsage != nil {
			usage = *finalUsage
		}
		// The client already got a 200 header, but a stream that broke partway
		// is audited as the failure it was.
		statusCode, errMsg := http.StatusOK, ""
		if streamErr != nil {
			statusCode, _ = providerErrorStatus(streamErr)
			errMsg = streamErr.Error()
			log.Printf("provider error mid-stream: %v", streamErr)
		}
		// PASS requestID HERE
		h.logRequest(c, teamID, apiKeyID, requestID, p, req, scanResult, usage, statusCode, startTime, errMsg)
		return
	}

	// --- 9. non-streaming path ---
	resp, err := p.ChatCompletion(c.Request.Context(), unifiedReq)
	if err != nil {
		statusCode, message := providerErrorStatus(err)
		log.Printf("provider error: %v", err)
		// PASS requestID HERE
		h.logRequest(c, teamID, apiKeyID, requestID, p, req, scanResult, provider.TokenUsage{}, statusCode, startTime, err.Error())
		c.JSON(statusCode, gin.H{"error": message})
		return
	}

	// --- 10. log successful request ---
	h.logRequest(c, teamID, apiKeyID, requestID, p, req, scanResult, resp.Usage, http.StatusOK, startTime, "")

	// --- 11. return OpenAI-compatible response ---
	c.JSON(http.StatusOK, gin.H{
		"id":         resp.ID,
		"object":     "chat.completion", // standard OpenAI shape match
		"created":    time.Now().Unix(),
		"model":      resp.Model,
		"request_id": requestID, // <--- Add this line here
		"choices": []gin.H{
			{
				"message": gin.H{
					"role":    "assistant",
					"content": resp.Content,
				},
				"finish_reason": resp.FinishReason,
				"index":         0,
			},
		},
		"usage": gin.H{
			"prompt_tokens":     resp.Usage.PromptTokens,
			"completion_tokens": resp.Usage.CompletionTokens,
			"total_tokens":      resp.Usage.TotalTokens,
		},
	})
}

// logRequest is a helper so we don't repeat audit logging in every path
func (h *Handler) logRequest(
	c *gin.Context,
	teamID any,
	apiKeyID interface{},
	requestID string, // <--- Added parameter
	p provider.Provider,
	req incomingRequest,
	scanResult pii.ScanResult,
	usage provider.TokenUsage,
	statusCode int,
	startTime time.Time,
	errMsg string,
) {
	teamIDStr, _ := teamID.(string)
	apiKeyIDStr, _ := apiKeyID.(string)

	entry := audit.LogEntry{
		TeamID:           teamIDStr,
		APIKeyID:         apiKeyIDStr,
		Provider:         p.Name(),
		Model:            req.Model,
		Endpoint:         "/v1/chat/completions",
		RequestID:        requestID, // from our previous step!
		PIIDetected:      scanResult.WasRedacted,
		RedactedFields:   scanResult.RedactedFields,
		RuleIDs:          scanResult.RuleIDs, // <--- Forward along the rule mappings
		PromptTokens:     usage.PromptTokens,
		CompletionTokens: usage.CompletionTokens,
		TotalTokens:      usage.TotalTokens,
		CostUSD:          p.CalculateCost(req.Model, usage),
		StatusCode:       statusCode,
		LatencyMS:        time.Since(startTime).Milliseconds(),
		ErrorMessage:     errMsg,
	}

	// fire and forget — don't block the response
	go func() {
		if err := h.logger.Log(context.Background(), entry); err != nil {
			log.Printf("audit log error: %v", err)
		}
	}()
}
