# 2. Rate limiter and API-key cache fail open when Redis is unreachable

## Status

Accepted

## Context

Two features are backed by Redis: the token-bucket rate limiter (`internal/ratelimit`) and the API-key lookup cache (`internal/cache`, consumed by `internal/auth/middleware.go`). Redis is a single dependency shared by both. If it goes down, every proxied request and every dashboard login touches a codepath that would otherwise fail.

Two options exist when the Redis call itself errors (timeout, connection refused, etc.):

1. **Fail closed** — treat a Redis error as "deny the request" / "auth cache miss forces a hard failure." This is the conventional default for anything security-adjacent.
2. **Fail open** — treat a Redis error as "allow the request" for rate limiting, and "fall back to a direct Postgres lookup" for the API-key cache.

## Decision

Fail open for rate limiting (`internal/ratelimit/limiter.go:99-105`, explicitly commented: "an outage in the rate limiter should not take down the whole API"), and degrade gracefully to Postgres-only auth when the cache is unavailable (`cmd/server/main.go:41-49`, `internal/auth/middleware.go`).

## Consequences

**Why fail open here specifically:**

- **Rate limiting is a throughput safeguard, not an authorization boundary.** Its job is to protect the proxy and the upstream LLM provider from being overwhelmed. If Redis is down, the *correct* behavior is "temporarily unlimited," not "reject all legitimate traffic" — a rate-limiter outage should never become a full outage for paying customers. This is different from something like the JWT/API-key check itself, which fails closed unconditionally (a Redis-cache miss for API key auth still validates against Postgres — it never skips authentication).
- **Redis here is a cache and an optimization, not the source of truth.** Postgres remains authoritative for API keys; Redis just avoids a DB round-trip on the hot path. A cache being unavailable degrading to "do the slower but correct thing" is the textbook cache-aside pattern, not a security compromise.
- **The error is still surfaced**, not swallowed — `Allow()` returns the error alongside `Allowed: true` specifically so the caller can log it (`log.Println("warning: redis unavailable, rate limiting is disabled")` in `main.go`). An operator watching logs will see the degraded state immediately, even though users don't feel it.

**What this trades away:**

- During a Redis outage, a single team could burst well past its configured rate limit, and there's no application-level backstop (e.g. no in-memory fallback limiter) — it truly goes unlimited until Redis recovers. For a self-hosted single/small-team deployment this is an acceptable window; a larger multi-tenant deployment might want a coarse in-process fallback limiter as a second line of defense.
- This decision does **not** extend to anything authentication- or authorization-related — those paths (JWT validation, API key hash verification against Postgres) fail closed regardless of Redis's health. Fail-open is scoped deliberately to throughput control and cache-aside lookups, not access control.
