package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Limiter implements a token-bucket rate limiter backed by Redis, so the
// limit is enforced correctly no matter how many server instances are running.
//
// The bucket refills continuously at `refillRate` tokens/sec up to `capacity`.
// Each allowed request consumes 1 token. This allows short bursts up to
// `capacity` while still capping sustained throughput at `refillRate`.
type Limiter struct {
	rdb        *redis.Client
	capacity   int64
	refillRate float64 // tokens per second
	script     *redis.Script
}

// NewLimiter builds a Limiter. capacity is the max burst size; refillRate is
// the steady-state requests/sec allowed once the bucket is empty.
func NewLimiter(rdb *redis.Client, capacity int64, refillRate float64) *Limiter {
	return &Limiter{
		rdb:        rdb,
		capacity:   capacity,
		refillRate: refillRate,
		script:     tokenBucketScript,
	}
}

// Result carries enough info for the middleware to set standard rate-limit headers.
type Result struct {
	Allowed   bool
	Remaining int64
	// ResetAfter is how long (in seconds) until the bucket is back at full capacity.
	ResetAfter float64
}

// tokenBucketScript runs atomically in Redis so concurrent requests from the
// same key (e.g. two proxy requests from the same team hitting different
// server instances at the same instant) can never both read "1 token left"
// and both proceed — Redis executes this as a single, uninterruptible step.
//
// KEYS[1] = bucket key
// ARGV[1] = capacity
// ARGV[2] = refill rate (tokens/sec)
// ARGV[3] = current unix time (seconds, float)
//
// Stored hash fields: "tokens" (float), "ts" (last refill timestamp, float)
var tokenBucketScript = redis.NewScript(`
local key = KEYS[1]
local capacity = tonumber(ARGV[1])
local refill_rate = tonumber(ARGV[2])
local now = tonumber(ARGV[3])

local bucket = redis.call("HMGET", key, "tokens", "ts")
local tokens = tonumber(bucket[1])
local last_ts = tonumber(bucket[2])

if tokens == nil then
  tokens = capacity
  last_ts = now
end

-- Refill based on elapsed time since last request
local elapsed = math.max(0, now - last_ts)
tokens = math.min(capacity, tokens + elapsed * refill_rate)

local allowed = 0
if tokens >= 1 then
  allowed = 1
  tokens = tokens - 1
end

redis.call("HMSET", key, "tokens", tokens, "ts", now)
-- Expire the key well after the bucket would naturally refill, so idle
-- buckets don't linger in Redis forever.
local ttl = math.ceil(capacity / refill_rate) + 60
redis.call("EXPIRE", key, ttl)

local reset_after = 0
if tokens < capacity then
  reset_after = (capacity - tokens) / refill_rate
end

return {allowed, math.floor(tokens), tostring(reset_after)}
`)

// Allow checks and consumes one token for the given key (e.g. "team:<id>" or
// "ip:<addr>"). Returns Result.Allowed = false if the bucket is empty.
//
// If Redis itself is unreachable, Allow fails open (returns Allowed = true)
// and surfaces the error so the caller can log it — an outage in the rate
// limiter should not take down the whole API.
func (l *Limiter) Allow(ctx context.Context, key string) (Result, error) {
	now := float64(time.Now().UnixNano()) / 1e9

	res, err := l.script.Run(ctx, l.rdb, []string{key}, l.capacity, l.refillRate, now).Result()
	if err != nil {
		return Result{Allowed: true}, fmt.Errorf("rate limiter redis error (failing open): %w", err)
	}

	vals, ok := res.([]interface{})
	if !ok || len(vals) != 3 {
		return Result{Allowed: true}, fmt.Errorf("unexpected rate limiter script result: %v", res)
	}

	allowed := vals[0].(int64) == 1
	remaining := vals[1].(int64)

	var resetAfter float64
	_, _ = fmt.Sscanf(vals[2].(string), "%f", &resetAfter)

	return Result{
		Allowed:    allowed,
		Remaining:  remaining,
		ResetAfter: resetAfter,
	}, nil
}
