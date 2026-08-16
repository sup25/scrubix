package ratelimit

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestLimiter(t *testing.T, capacity int64, refillRate float64) *Limiter {
	t.Helper()

	mr := miniredis.RunT(t) // auto-closed on test cleanup
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	return NewLimiter(rdb, capacity, refillRate)
}

func TestLimiter_AllowsUpToCapacityThenDenies(t *testing.T) {
	limiter := newTestLimiter(t, 3, 1)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		res, err := limiter.Allow(ctx, "team:test")
		require.NoError(t, err)
		assert.True(t, res.Allowed, "request %d should be allowed within capacity", i+1)
	}

	res, err := limiter.Allow(ctx, "team:test")
	require.NoError(t, err)
	assert.False(t, res.Allowed, "request beyond capacity should be denied")
}

func TestLimiter_SeparateKeysHaveIndependentBuckets(t *testing.T) {
	limiter := newTestLimiter(t, 1, 1)
	ctx := context.Background()

	resA, err := limiter.Allow(ctx, "team:a")
	require.NoError(t, err)
	assert.True(t, resA.Allowed)

	resB, err := limiter.Allow(ctx, "team:b")
	require.NoError(t, err)
	assert.True(t, resB.Allowed, "a different key must have its own bucket")
}

func TestLimiter_FailsOpenWhenRedisUnreachable(t *testing.T) {
	// Point at a closed connection so every call errors immediately.
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", DialTimeout: 500 * time.Millisecond})
	defer rdb.Close()

	limiter := NewLimiter(rdb, 10, 1)
	res, err := limiter.Allow(context.Background(), "team:test")

	assert.Error(t, err, "the underlying redis error should be surfaced for logging")
	assert.True(t, res.Allowed, "must fail open so a Redis outage doesn't take down the API")
}
