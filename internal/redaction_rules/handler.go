package redaction_rules

import (
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/sup25/scrubix/internal/db/generated"
	"github.com/sup25/scrubix/internal/provider"
)

type Handler struct {
	queries *db.Queries
	// generator is used only by GenerateFromExamples; nil-safe (that
	// endpoint reports itself unavailable rather than panicking) so tests
	// and any future caller can omit it.
	generator provider.Provider
}

func NewHandler(pool *pgxpool.Pool, generator provider.Provider) *Handler {
	return &Handler{
		queries:   db.New(pool),
		generator: generator,
	}
}

// parseUUID converts a string team/rule ID from Gin context into pgtype.UUID
func parseUUID(s string) (pgtype.UUID, error) {
	var u pgtype.UUID
	err := u.Scan(s)
	return u, err
}

// List — GET /v1/redaction-rules
func (h *Handler) List(c *gin.Context) {
	teamID, _ := c.Get("team_id")
	teamUUID, err := parseUUID(teamID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid team_id"})
		return
	}

	rules, err := h.queries.ListRedactionRules(c.Request.Context(), teamUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch rules"})
		return
	}

	// return empty array instead of null
	if rules == nil {
		rules = []db.RedactionRule{}
	}

	c.JSON(http.StatusOK, rules)
}

// Create — POST /v1/redaction-rules
func (h *Handler) Create(c *gin.Context) {
	teamID, _ := c.Get("team_id")
	teamUUID, err := parseUUID(teamID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid team_id"})
		return
	}

	var input struct {
		Name        string `json:"name" binding:"required"`
		Pattern     string `json:"pattern" binding:"required"`
		Replacement string `json:"replacement" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// validate regex before saving — catch bad patterns early
	if _, err := regexp.Compile(input.Pattern); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid regex pattern: " + err.Error()})
		return
	}

	rule, err := h.queries.CreateRedactionRule(c.Request.Context(), db.CreateRedactionRuleParams{
		TeamID:      teamUUID,
		Name:        input.Name,
		Pattern:     input.Pattern,
		Replacement: input.Replacement,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create rule"})
		return
	}

	c.JSON(http.StatusCreated, rule)
}

// Toggle — PATCH /v1/redaction-rules/:id
func (h *Handler) Toggle(c *gin.Context) {
	teamID, _ := c.Get("team_id")
	teamUUID, err := parseUUID(teamID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid team_id"})
		return
	}

	ruleUUID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid rule id"})
		return
	}

	var input struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rule, err := h.queries.ToggleRedactionRule(c.Request.Context(), db.ToggleRedactionRuleParams{
		Enabled: input.Enabled,
		ID:      ruleUUID,
		TeamID:  teamUUID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update rule"})
		return
	}

	c.JSON(http.StatusOK, rule)
}

// Delete — DELETE /v1/redaction-rules/:id
func (h *Handler) Delete(c *gin.Context) {
	teamID, _ := c.Get("team_id")
	teamUUID, err := parseUUID(teamID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid team_id"})
		return
	}

	ruleUUID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid rule id"})
		return
	}

	err = h.queries.DeleteRedactionRule(c.Request.Context(), db.DeleteRedactionRuleParams{
		ID:     ruleUUID,
		TeamID: teamUUID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete rule"})
		return
	}

	c.Status(http.StatusNoContent)
}
