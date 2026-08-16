package redaction_rules

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/sup25/scrubix/internal/testutil"
	"github.com/stretchr/testify/require"
)

// newTestRouter builds a minimal Gin router with team_id pre-seeded in
// context, mirroring what the real JWT middleware sets in production.
func newTestRouter(h *Handler, teamID string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("team_id", teamID)
		c.Next()
	})
	r.GET("/v1/redaction-rules", h.List)
	r.POST("/v1/redaction-rules", h.Create)
	r.PATCH("/v1/redaction-rules/:id", h.Toggle)
	r.DELETE("/v1/redaction-rules/:id", h.Delete)
	return r
}

func TestRedactionRules_CreateListToggleDelete_RoundTrip(t *testing.T) {
	pool := testutil.NewTestPool(t)
	teamID := testutil.NewTestTeam(t, pool)

	h := NewHandler(pool, nil)
	router := newTestRouter(h, teamID)

	// Create
	createBody, _ := json.Marshal(map[string]string{
		"name":        "employee id",
		"pattern":     `EMP-\d{4}`,
		"replacement": "[EMPLOYEE_ID_REDACTED]",
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/redaction-rules", bytes.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	var created struct {
		ID      string `json:"id"`
		Enabled bool   `json:"enabled"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))
	require.NotEmpty(t, created.ID)
	require.True(t, created.Enabled, "rules default to enabled")

	// List
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/v1/redaction-rules", nil)
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var list []struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
	require.Len(t, list, 1)
	require.Equal(t, created.ID, list[0].ID)

	// Toggle off
	toggleBody, _ := json.Marshal(map[string]bool{"enabled": false})
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/v1/redaction-rules/"+created.ID, bytes.NewReader(toggleBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var toggled struct {
		Enabled bool `json:"enabled"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &toggled))
	require.False(t, toggled.Enabled)

	// Delete
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/v1/redaction-rules/"+created.ID, nil)
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusNoContent, w.Code)

	// Confirm gone
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/v1/redaction-rules", nil)
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
	require.Empty(t, list)
}

func TestRedactionRules_Create_RejectsInvalidRegex(t *testing.T) {
	pool := testutil.NewTestPool(t)
	teamID := testutil.NewTestTeam(t, pool)

	h := NewHandler(pool, nil)
	router := newTestRouter(h, teamID)

	body, _ := json.Marshal(map[string]string{
		"name":        "broken",
		"pattern":     `(unterminated`,
		"replacement": "[REDACTED]",
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/redaction-rules", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)
}
