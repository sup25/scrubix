package api_key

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
	r.GET("/v1/api-keys", h.List)
	r.POST("/v1/api-keys", h.Create)
	r.DELETE("/v1/api-keys/:id", h.Revoke)
	return r
}

func TestAPIKeys_CreateListRevoke_RoundTrip(t *testing.T) {
	pool := testutil.NewTestPool(t)
	teamID := testutil.NewTestTeam(t, pool)

	h := NewHandler(pool, nil) // nil cache: falls back to Postgres-only, same as prod with Redis down
	router := newTestRouter(h, teamID)

	// Create
	createBody, _ := json.Marshal(map[string]string{"name": "ci key"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/api-keys", bytes.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	var created CreateKeyResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))
	require.NotEmpty(t, created.ID)
	require.Contains(t, created.RawKey, "sk-scrubix-")

	// List
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/v1/api-keys", nil)
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var list []struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
	require.Len(t, list, 1)
	require.Equal(t, created.ID, list[0].ID)

	// Revoke
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/v1/api-keys/"+created.ID, nil)
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
}

func TestAPIKeys_Create_RequiresName(t *testing.T) {
	pool := testutil.NewTestPool(t)
	teamID := testutil.NewTestTeam(t, pool)

	h := NewHandler(pool, nil)
	router := newTestRouter(h, teamID)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/api-keys", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)
}
