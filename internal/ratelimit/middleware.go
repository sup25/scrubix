package ratelimit

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Defaults — tune these based on real usage once you have some. These are
// starting points, not measured values.
const (
	// Proxy routes: generous burst (30 requests in a spike), sustained ~5 req/sec per team.
	ProxyBucketCapacity   = 30
	ProxyBucketRefillRate = 5.0

	// Auth routes (login/register): tight — this is brute-force protection,
	// not throughput management. 10 attempts burst, refilling slowly.
	AuthBucketCapacity   = 10
	AuthBucketRefillRate = 0.5 // 1 attempt every 2 seconds sustained
)

// TeamRateLimit limits proxy routes by team_id. Must run AFTER RequireAPIKey()
// in the middleware chain, since it depends on "team_id" already being set
// in the Gin context.
func TeamRateLimit(limiter *Limiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		teamID, exists := c.Get("team_id")
		if !exists {
			// Should never happen if this runs after RequireAPIKey, but don't
			// let a missing team_id silently skip rate limiting either.
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		key := "ratelimit:team:" + teamID.(string)
		enforceLimit(c, limiter, key, ProxyBucketCapacity)
	}
}

// IPRateLimit limits public auth routes (login/register) by client IP,
// since there's no team_id available before authentication succeeds.
func IPRateLimit(limiter *Limiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := "ratelimit:ip:" + c.ClientIP()
		enforceLimit(c, limiter, key, AuthBucketCapacity)
	}
}

func enforceLimit(c *gin.Context, limiter *Limiter, key string, capacity int64) {
	result, err := limiter.Allow(c.Request.Context(), key)
	if err != nil {
		// Fail open: log it, but don't block the request over a Redis outage.
		log.Printf("warning: rate limiter error for key %s, allowing request: %v", key, err)
	}

	c.Header("X-RateLimit-Limit", strconv.FormatInt(capacity, 10))
	c.Header("X-RateLimit-Remaining", strconv.FormatInt(result.Remaining, 10))
	c.Header("X-RateLimit-Reset", strconv.FormatFloat(result.ResetAfter, 'f', 0, 64))

	if !result.Allowed {
		c.Header("Retry-After", strconv.FormatFloat(result.ResetAfter, 'f', 0, 64))
		c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
			"error": "rate limit exceeded, please slow down",
		})
		return
	}

	c.Next()
}
