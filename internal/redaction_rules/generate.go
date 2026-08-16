package redaction_rules

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sup25/scrubix/internal/provider"
)

type generateRequest struct {
	Examples []string `json:"examples" binding:"required,min=2,max=5,dive,required,max=200"`
}

type generateResponse struct {
	Pattern string `json:"pattern"`
}

const generatePromptTemplate = `You are helping configure a PII redaction system. Given example strings that should be matched and redacted, generate a single regular expression that matches all of them.

Requirements:
- Output ONLY the regular expression pattern itself. No explanation, no markdown code fences, no surrounding quotes.
- The pattern must be valid Go RE2 syntax (Go's regexp package) — no lookaheads, no lookbehinds, no backreferences, since RE2 does not support them.
- The pattern must match every example given, but should generalize sensibly to similar values rather than being a literal alternation of only the given examples (e.g. prefer a general shape like "letters, dash, N digits" over "example1|example2|example3").
- Keep the pattern reasonably specific — don't make it so broad it would match unrelated ordinary text.

Examples to match:
%s

Regular expression:`

// buildGeneratePrompt formats the examples into the instruction template.
func buildGeneratePrompt(examples []string) string {
	var lines strings.Builder
	for _, ex := range examples {
		_, _ = fmt.Fprintf(&lines, "- %q\n", ex)
	}
	return fmt.Sprintf(generatePromptTemplate, lines.String())
}

// extractPattern strips common LLM response formatting (markdown code fences,
// backticks, surrounding quotes/whitespace) to recover the bare regex string.
func extractPattern(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "```regex")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	s = strings.Trim(s, "`")
	s = strings.TrimSpace(s)
	s = strings.Trim(s, `"'`)
	return strings.TrimSpace(s)
}

// validateGeneratedPattern compiles the candidate pattern and confirms it
// actually matches every example the caller provided. LLM output is never
// trusted blindly — a pattern that fails to compile or doesn't match what
// the user asked for is rejected here rather than shown to them.
func validateGeneratedPattern(pattern string, examples []string) (*regexp.Regexp, error) {
	if pattern == "" {
		return nil, fmt.Errorf("model returned an empty pattern")
	}

	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("generated pattern is not a valid regular expression: %w", err)
	}

	for _, ex := range examples {
		if !compiled.MatchString(ex) {
			return nil, fmt.Errorf("generated pattern does not match example %q", ex)
		}
	}

	return compiled, nil
}

// generatorModel is a fixed, always-available model for this internal utility
// call — the user never picks a model for this, so there's no need to expose
// provider routing here the way the main proxy endpoint does.
const generatorModel = "llama-3.1-8b-instant"

// GenerateFromExamples — POST /v1/redaction-rules/generate
// Takes 2-5 example strings and asks the LLM for a regex that matches them,
// validating the result before returning it. The pattern is never saved here —
// the frontend populates the create-rule form with it so the user reviews
// (and can edit) it before actually submitting Create.
func (h *Handler) GenerateFromExamples(c *gin.Context) {
	var req generateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "provide 2-5 non-empty examples (each under 200 characters)"})
		return
	}

	if h.generator == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "pattern generation is not available"})
		return
	}

	resp, err := h.generator.ChatCompletion(c.Request.Context(), &provider.UnifiedRequest{
		Model:       generatorModel,
		Messages:    []provider.Message{{Role: provider.RoleUser, Content: buildGeneratePrompt(req.Examples)}},
		Temperature: 0,
		MaxTokens:   100,
	})
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to generate a pattern, please try again"})
		return
	}

	candidate := extractPattern(resp.Content)
	if _, err := validateGeneratedPattern(candidate, req.Examples); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": "couldn't generate a reliable pattern from those examples — try rephrasing them or adding one more",
		})
		return
	}

	c.JSON(http.StatusOK, generateResponse{Pattern: candidate})
}
