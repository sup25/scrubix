package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// APIKeyCachePrefix namespaces API-key cache entries so they don't collide
// with other keys we may store in Redis later (rate limiting, etc.).
const APIKeyCachePrefix = "apikey:"

// APIKeyCacheTTL controls how long a validated API key stays cached before
// falling back to Postgres again. Kept short-ish since revocation relies on
// explicit invalidation (see Delete), not just TTL expiry.
const APIKeyCacheTTL = 10 * time.Minute

// APIKeyCacheKey builds the Redis key for a given hashed API key.
func APIKeyCacheKey(hashedKey string) string {
	return APIKeyCachePrefix + hashedKey
}

// Client wraps a go-redis client with the small set of operations Scrubix needs.
type Client struct {
	rdb *redis.Client
}

// NewClient parses REDIS_URL and opens a connection, verifying it with a PING.
// Returns an error if Redis is unreachable so callers can decide whether to
// fail startup or run in a degraded (DB-only) mode.
func NewClient(redisURL string) (*Client, error) {
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}

	rdb := redis.NewClient(opt)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &Client{rdb: rdb}, nil
}

// Get returns the raw string value for key, or redis.Nil error if not found.
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	return c.rdb.Get(ctx, key).Result()
}

// Set stores value under key with the given TTL.
func (c *Client) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return c.rdb.Set(ctx, key, value, ttl).Err()
}

// Delete removes key immediately. Used for cache invalidation on API key revoke.
func (c *Client) Delete(ctx context.Context, key string) error {
	return c.rdb.Del(ctx, key).Err()
}

// Raw exposes the underlying go-redis client for callers that need lower-level
// operations (e.g. running Lua scripts for atomic rate limiting) rather than
// the simple Get/Set/Delete wrapper above. Prefer the wrapper methods where possible.
func (c *Client) Raw() *redis.Client {
	return c.rdb
}

// Close closes the underlying Redis connection. Call this on server shutdown.
func (c *Client) Close() error {
	return c.rdb.Close()
}

// IsMiss reports whether err represents a normal "key not found" result
// (as opposed to a real connection/Redis error). Callers use this to decide
// whether to fall back to Postgres silently vs. log a warning.
func IsMiss(err error) bool {
	return err == redis.Nil
}
