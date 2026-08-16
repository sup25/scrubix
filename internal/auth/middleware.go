package auth

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	// Replace this import path with your actual module name if different!
	"github.com/sup25/scrubix/internal/cache"
	db "github.com/sup25/scrubix/internal/db/generated"
)

// 1. Dashboard Authentication (JWT-based)

// JWTMiddleware protects dashboard routes
// expects: Authorization: Bearer <jwt>
func JWTMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, err := c.Cookie("scrubix_token")
		if err != nil || tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing or invalid session"})
			c.Abort()
			return
		}

		claims, err := ValidateToken(tokenString, jwtSecret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			c.Abort()
			return
		}

		// attach claims to context for downstream handlers
		c.Set("user_id", claims.UserID)
		c.Set("team_id", claims.TeamID)
		c.Set("team_name", claims.TeamName)
		c.Set("role", claims.Role)
		c.Set("email", claims.Email)

		c.Next()
	}
}

// 2. Proxy Authentication (API Key-based)

type AuthMiddleware struct {
	queries *db.Queries
	cache   *cache.Client // nil-safe: if Redis is unavailable, we just always hit Postgres
}

// NewAuthMiddleware wires up sqlc queries and the Redis cache client.
// cacheClient may be nil (e.g. Redis down at startup) — RequireAPIKey degrades
// gracefully to DB-only lookups in that case.
func NewAuthMiddleware(pool *pgxpool.Pool, cacheClient *cache.Client) *AuthMiddleware {
	return &AuthMiddleware{
		queries: db.New(pool),
		cache:   cacheClient,
	}
}

// cachedAPIKeyInfo is the JSON shape stored in Redis for a validated API key.
type cachedAPIKeyInfo struct {
	TeamID   string `json:"team_id"`
	ApiKeyID string `json:"api_key_id"`
	TeamName string `json:"team_name"`
}

// RequireAPIKey validates the incoming request header, checking Redis first
// and falling back to Postgres on a cache miss (or if Redis is unavailable).
func (m *AuthMiddleware) RequireAPIKey() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			return
		}

		// Support both "Bearer sk_scrubix_..." and plain "sk_scrubix_..." formats
		parts := strings.Split(authHeader, " ")
		var rawKey string
		if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
			rawKey = parts[1]
		} else {
			rawKey = parts[0]
		}

		if rawKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "API key cannot be empty"})
			return
		}

		// 1. Hash the incoming plaintext key using our auth hashing method
		hashedKey := HashAPIKey(rawKey)
		cacheKey := cache.APIKeyCacheKey(hashedKey)

		// 2. Try Redis first, if we have a client
		if m.cache != nil {
			cached, err := m.cache.Get(c.Request.Context(), cacheKey)
			if err == nil {
				var info cachedAPIKeyInfo
				if jsonErr := json.Unmarshal([]byte(cached), &info); jsonErr == nil {
					c.Set("team_id", info.TeamID)
					c.Set("api_key_id", info.ApiKeyID)
					c.Set("team_name", info.TeamName)
					c.Next()
					return
				}
				// Malformed cache entry — fall through to DB and overwrite it below.
			}
			// cache.IsMiss(err) == true is the expected/common case; any other
			// error (Redis down) also falls through to Postgres rather than failing the request.
		}

		// 3. Cache miss (or no cache) — query the database using the sqlc-generated code
		apiKeyInfo, err := m.queries.GetApiKeyWithTeam(c.Request.Context(), hashedKey)
		if err != nil {
			// If not found, pgx returns pgx.ErrNoRows which gets handled as unauthorized
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or revoked API key"})
			return
		}

		teamIDStr := apiKeyInfo.TeamID.String()
		apiKeyIDStr := apiKeyInfo.ApiKeyID.String()

		// 4. Attach team_id and api_key_id to the Gin context for downstream logs/handlers
		c.Set("team_id", teamIDStr)
		c.Set("api_key_id", apiKeyIDStr)
		c.Set("team_name", apiKeyInfo.TeamName)

		// 5. Populate the cache so the next request with this key skips Postgres
		if m.cache != nil {
			payload, jsonErr := json.Marshal(cachedAPIKeyInfo{
				TeamID:   teamIDStr,
				ApiKeyID: apiKeyIDStr,
				TeamName: apiKeyInfo.TeamName,
			})
			if jsonErr == nil {
				// Best-effort: a failed cache write should never fail the request.
				_ = m.cache.Set(c.Request.Context(), cacheKey, string(payload), cache.APIKeyCacheTTL)
			}
		}

		c.Next()
	}
}
