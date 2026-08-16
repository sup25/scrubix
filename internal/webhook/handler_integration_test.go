package webhook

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

func newTestRouter(h *Handler, teamID string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("team_id", teamID)
		c.Next()
	})
	r.GET("/v1/webhook-alerts", h.List)
	r.POST("/v1/webhook-alerts", h.Create)
	r.PATCH("/v1/webhook-alerts/:id", h.Toggle)
	r.DELETE("/v1/webhook-alerts/:id", h.Delete)
	return r
}

func TestWebhookAlerts_CreateListToggleDelete_RoundTrip(t *testing.T) {
	pool := testutil.NewTestPool(t)
	teamID := testutil.NewTestTeam(t, pool)

	h := NewHandler(pool)
	router := newTestRouter(h, teamID)

	// Create
	createBody, _ := json.Marshal(map[string]string{
		"event_type": EventPIIDetected,
		"url":        "https://example.com/hooks/scrubix",
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/webhook-alerts", bytes.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	var created struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))
	require.NotEmpty(t, created.ID)
	require.Len(t, created.Secret, 64, "secret is returned in full, unmasked, only at creation")

	// List — secret must now be masked
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/v1/webhook-alerts", nil)
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var list []struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
	require.Len(t, list, 1)
	require.Equal(t, created.ID, list[0].ID)
	require.NotEqual(t, created.Secret, list[0].Secret, "list must never return the raw secret again")

	// Toggle off
	toggleBody, _ := json.Marshal(map[string]bool{"enabled": false})
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/v1/webhook-alerts/"+created.ID, bytes.NewReader(toggleBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	// Delete
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/v1/webhook-alerts/"+created.ID, nil)
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusNoContent, w.Code)
}

func TestWebhookAlerts_Create_RejectsUnknownEventType(t *testing.T) {
	pool := testutil.NewTestPool(t)
	teamID := testutil.NewTestTeam(t, pool)

	h := NewHandler(pool)
	router := newTestRouter(h, teamID)

	body, _ := json.Marshal(map[string]string{
		"event_type": "not_a_real_event",
		"url":        "https://example.com/hooks/scrubix",
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/webhook-alerts", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestWebhookAlerts_Create_RejectsNonHTTPURL(t *testing.T) {
	pool := testutil.NewTestPool(t)
	teamID := testutil.NewTestTeam(t, pool)

	h := NewHandler(pool)
	router := newTestRouter(h, teamID)

	body, _ := json.Marshal(map[string]string{
		"event_type": EventPIIDetected,
		"url":        "ftp://example.com/hook",
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/webhook-alerts", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)
}
