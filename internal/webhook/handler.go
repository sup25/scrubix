package webhook

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/sup25/scrubix/internal/db/generated"
)

type Handler struct {
	queries *db.Queries
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{queries: db.New(pool)}
}

func parseUUID(s string) (pgtype.UUID, error) {
	var u pgtype.UUID
	err := u.Scan(s)
	return u, err
}

// generateSecret creates a random 32-byte signing secret, hex-encoded.
// Secrets are always generated server-side — never accepted from the
// client — so a weak or guessable secret can never be configured.
func generateSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// maskSecret shows only the last 4 characters, for display in List responses.
// The full secret is only ever returned once, at creation time.
func maskSecret(secret string) string {
	if len(secret) <= 4 {
		return "••••"
	}
	return "••••••••" + secret[len(secret)-4:]
}

// List — GET /v1/webhook-alerts
func (h *Handler) List(c *gin.Context) {
	teamID, _ := c.Get("team_id")
	teamUUID, err := parseUUID(teamID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid team_id"})
		return
	}

	alerts, err := h.queries.ListWebhookAlerts(c.Request.Context(), teamUUID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch webhook alerts"})
		return
	}

	if alerts == nil {
		alerts = []db.WebhookAlert{}
	}

	// mask secrets before returning — the full value was only shown at creation
	type maskedAlert struct {
		ID        pgtype.UUID        `json:"id"`
		TeamID    pgtype.UUID        `json:"team_id"`
		EventType string             `json:"event_type"`
		Url       string             `json:"url"`
		Secret    string             `json:"secret"`
		Enabled   bool               `json:"enabled"`
		CreatedAt pgtype.Timestamptz `json:"created_at"`
	}
	out := make([]maskedAlert, 0, len(alerts))
	for _, a := range alerts {
		out = append(out, maskedAlert{
			ID:        a.ID,
			TeamID:    a.TeamID,
			EventType: a.EventType,
			Url:       a.Url,
			Secret:    maskSecret(a.Secret),
			Enabled:   a.Enabled,
			CreatedAt: a.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, out)
}

// Create — POST /v1/webhook-alerts
func (h *Handler) Create(c *gin.Context) {
	teamID, _ := c.Get("team_id")
	teamUUID, err := parseUUID(teamID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid team_id"})
		return
	}

	var input struct {
		EventType string `json:"event_type" binding:"required"`
		URL       string `json:"url" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !IsValidEventType(input.EventType) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unknown event_type: " + input.EventType})
		return
	}

	parsed, err := url.ParseRequestURI(input.URL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url must be a valid http/https URL"})
		return
	}

	secret, err := generateSecret()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate signing secret"})
		return
	}

	alert, err := h.queries.CreateWebhookAlert(c.Request.Context(), db.CreateWebhookAlertParams{
		TeamID:    teamUUID,
		EventType: input.EventType,
		Url:       input.URL,
		Secret:    secret,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create webhook alert"})
		return
	}

	// Full secret is returned here ONLY — the client must copy it now to
	// configure signature verification on their receiving end.
	c.JSON(http.StatusCreated, alert)
}

// Toggle — PATCH /v1/webhook-alerts/:id
func (h *Handler) Toggle(c *gin.Context) {
	teamID, _ := c.Get("team_id")
	teamUUID, err := parseUUID(teamID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid team_id"})
		return
	}

	alertUUID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid alert id"})
		return
	}

	var input struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	alert, err := h.queries.ToggleWebhookAlert(c.Request.Context(), db.ToggleWebhookAlertParams{
		Enabled: input.Enabled,
		ID:      alertUUID,
		TeamID:  teamUUID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update webhook alert"})
		return
	}

	alert.Secret = maskSecret(alert.Secret)
	c.JSON(http.StatusOK, alert)
}

// Delete — DELETE /v1/webhook-alerts/:id
func (h *Handler) Delete(c *gin.Context) {
	teamID, _ := c.Get("team_id")
	teamUUID, err := parseUUID(teamID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid team_id"})
		return
	}

	alertUUID, err := parseUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid alert id"})
		return
	}

	err = h.queries.DeleteWebhookAlert(c.Request.Context(), db.DeleteWebhookAlertParams{
		ID:     alertUUID,
		TeamID: teamUUID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete webhook alert"})
		return
	}

	c.Status(http.StatusNoContent)
}
