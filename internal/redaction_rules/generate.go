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
- The pattern is searched for inside longer text, so do not anchor it with ^ or $.

The letters and digits in the examples are random stand-ins; only their format is meaningful. If the same word appears in every example, treat it as fixed text and copy it exactly.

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

var (
	leadingAnchor  = regexp.MustCompile(`^(\(\?[a-zA-Z]+\))?(?:\^|\\A)`)
	trailingAnchor = regexp.MustCompile(`(^|[^\\])(\\\\)*(\$|\\z)$`)
)

// unanchor replaces a ^ at the start and a $ at the end of a pattern, which
// would stop it matching inside a sentence. Where every example starts (or
// ends) with a word character, a word boundary takes the anchor's place.
func unanchor(pattern string, examples []string) string {
	if m := leadingAnchor.FindStringSubmatchIndex(pattern); m != nil {
		flags := ""
		if m[2] >= 0 {
			flags = pattern[m[2]:m[3]]
		}
		pattern = flags + boundary(examples, func(ex string) byte { return ex[0] }) + pattern[m[1]:]
	}
	if m := trailingAnchor.FindStringSubmatchIndex(pattern); m != nil {
		pattern = pattern[:m[6]] + boundary(examples, func(ex string) byte { return ex[len(ex)-1] })
	}
	return pattern
}

// boundary returns \b if edge picks a word character from every example.
func boundary(examples []string, edge func(string) byte) string {
	for _, ex := range examples {
		if c := edge(ex); c != '_' && (c < '0' || c > '9') && !isASCIILetter(rune(c)) {
			return ""
		}
	}
	return `\b`
}

// matchesInSentence reports whether re finds the whole of example when it sits
// inside other text, which is how rules are applied to real messages.
func matchesInSentence(re *regexp.Regexp, example string) bool {
	const before, after = "This is ", " as given."
	for _, m := range re.FindAllStringIndex(before+example+after, -1) {
		if m[0] <= len(before) && m[1] >= len(before)+len(example) {
			return true
		}
	}
	return false
}

// validateGeneratedPattern compiles the candidate pattern and confirms it
// matches all of every example the caller provided, in the middle of a sentence. LLM output is never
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
		if !matchesInSentence(compiled, ex) {
			return nil, fmt.Errorf("generated pattern does not match example %q", ex)
		}
	}

	return compiled, nil
}

// generatorModel is a fixed, always-available model for this internal utility
// call — the user never picks a model for this, so there's no need to expose
// provider routing here the way the main proxy endpoint does.
const generatorModel = "openai/gpt-oss-20b"

// generatorMaxTokens leaves room for the model's reasoning, which comes before
// the short pattern it answers with.
const generatorMaxTokens = 1500

// GenerateFromExamples — POST /v1/redaction-rules/generate
// Takes 2-5 example strings and asks the LLM for a regex that matches them,
// validating the result before returning it. The examples are likely real PII,
// so only masked versions are sent; validation uses the originals, locally.
// The pattern is never saved here — the frontend populates the create-rule form with it so the user reviews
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

	masked, restore := maskExamples(req.Examples)

	resp, err := h.generator.ChatCompletion(c.Request.Context(), &provider.UnifiedRequest{
		Model:       generatorModel,
		Messages:    []provider.Message{{Role: provider.RoleUser, Content: buildGeneratePrompt(masked)}},
		Temperature: 0,
		MaxTokens:   generatorMaxTokens,
	})
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "failed to generate a pattern, please try again"})
		return
	}

	candidate := unanchor(restore.Replace(extractPattern(resp.Content)), req.Examples)
	if _, err := validateGeneratedPattern(candidate, req.Examples); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": "couldn't generate a reliable pattern from those examples — try rephrasing them or adding one more",
		})
		return
	}

	c.JSON(http.StatusOK, generateResponse{Pattern: candidate})
}
