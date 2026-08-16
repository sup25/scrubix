package api_key

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	// Adjust these import paths to match your exact module name from go.mod
	"github.com/sup25/scrubix/internal/auth"
	"github.com/sup25/scrubix/internal/cache"
	db "github.com/sup25/scrubix/internal/db/generated"
)

type Handler struct {
	pool  *pgxpool.Pool
	cache *cache.Client // nil-safe: if Redis is unavailable, revoke just skips cache invalidation
}

func NewHandler(pool *pgxpool.Pool, cacheClient *cache.Client) *Handler {
	return &Handler{pool: pool, cache: cacheClient}
}

type CreateKeyRequest struct {
	Name string `json:"name" binding:"required"`
}

type CreateKeyResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	KeyPrefix string `json:"key_prefix"`
	RawKey    string `json:"raw_key"` // Returned once so the user can copy it
	CreatedAt string `json:"created_at"`
}

// List handles: GET /v1/api-keys
func (h *Handler) List(c *gin.Context) {
	teamID, exists := c.Get("team_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	parsedUUID, err := uuid.Parse(teamID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid team uuid"})
		return
	}

	q := db.New(h.pool)
	keys, err := q.ListAPIKeys(c.Request.Context(), pgtype.UUID{Bytes: parsedUUID, Valid: true})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list keys: " + err.Error()})
		return
	}

	type keyResponse struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		KeyPrefix string `json:"key_prefix"`
		CreatedAt string `json:"created_at"`
	}

	res := make([]keyResponse, len(keys))
	for i, k := range keys {
		var idStr string
		if k.ID.Valid {
			idStr = uuid.UUID(k.ID.Bytes).String()
		}
		res[i] = keyResponse{
			ID:        idStr,
			Name:      k.Name,
			KeyPrefix: k.KeyPrefix,
			CreatedAt: k.CreatedAt.Time.Format("2006-01-02 15:04:05"),
		}
	}

	c.JSON(http.StatusOK, res)
}

// Create handles: POST /v1/api-keys
func (h *Handler) Create(c *gin.Context) {
	teamID, exists := c.Get("team_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req CreateKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	parsedTeamUUID, err := uuid.Parse(teamID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid team uuid"})
		return
	}

	// Uses GenerateAPIKey function from your existing internal/auth package
	rawKey, hash, prefix, err := auth.GenerateAPIKey()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate secure key"})
		return
	}

	newKeyID := uuid.New()
	q := db.New(h.pool)
	newKey, err := q.CreateApiKey(c.Request.Context(), db.CreateApiKeyParams{
		ID:        pgtype.UUID{Bytes: newKeyID, Valid: true},
		TeamID:    pgtype.UUID{Bytes: parsedTeamUUID, Valid: true},
		Name:      req.Name,
		KeyHash:   hash,
		KeyPrefix: prefix,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save key: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, CreateKeyResponse{
		ID:        uuid.UUID(newKey.ID.Bytes).String(),
		Name:      newKey.Name,
		KeyPrefix: newKey.KeyPrefix,
		RawKey:    rawKey,
		CreatedAt: newKey.CreatedAt.Time.Format("2006-01-02 15:04:05"),
	})
}

// Revoke handles: DELETE /v1/api-keys/:id
func (h *Handler) Revoke(c *gin.Context) {
	teamID, exists := c.Get("team_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	keyID := c.Param("id")
	parsedKeyUUID, err := uuid.Parse(keyID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid key uuid"})
		return
	}

	parsedTeamUUID, err := uuid.Parse(teamID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid team uuid"})
		return
	}

	q := db.New(h.pool)
	keyHash, err := q.RevokeAPIKey(c.Request.Context(), db.RevokeAPIKeyParams{
		ID:     pgtype.UUID{Bytes: parsedKeyUUID, Valid: true},
		TeamID: pgtype.UUID{Bytes: parsedTeamUUID, Valid: true},
	})
	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to revoke key: " + err.Error()})
		return
	}

	// Invalidate the Redis cache entry immediately so the revoked key stops
	// working right away instead of continuing to pass auth until its TTL expires.
	if h.cache != nil {
		cacheKey := cache.APIKeyCacheKey(keyHash)
		if delErr := h.cache.Delete(c.Request.Context(), cacheKey); delErr != nil {
			// Non-fatal: the key is already revoked in Postgres, which is the source
			// of truth. Worst case the cache entry lingers until TTL expiry.
			// Still worth logging so a pattern of Redis failures doesn't go unnoticed.
			log.Printf("warning: failed to invalidate api key cache for revoked key: %v", delErr)
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "API key revoked successfully"})
}
