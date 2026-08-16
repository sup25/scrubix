# 3. Audit logging and webhook dispatch are async and never fail the proxied request

## Status

Accepted

## Context

Every proxied chat completion (`internal/proxy/handler.go`) does three things beyond forwarding the request: scans for PII, writes an audit log row (plus one `redaction_events` row per detected field type), and — if PII was found — dispatches a webhook notification to any configured alert URLs (`internal/webhook/dispatcher.go`). The webhook step in particular can involve a slow or unreachable third-party endpoint, with a retry/backoff schedule that can take several seconds per attempt.

The question is whether the response the client is waiting on for their LLM completion should block on any of this bookkeeping.

## Decision

Audit logging runs synchronously within the request (it's cheap — a single transactional Postgres round-trip), but webhook dispatch is fully asynchronous: `Dispatcher.Dispatch()` launches a goroutine and returns immediately (`internal/webhook/dispatcher.go:48-50`), explicitly documented as "never blocks the caller; never returns an error — a webhook failing must never fail the underlying proxy request."

## Consequences

**Why this split:**

- **The proxied response is the product.** A user waiting on an LLM completion should never see added latency — let alone a failure — because a webhook URL they configured for alerting happens to be down or slow. The core value proposition (redact PII, forward to the provider, return the answer) must be decoupled from side-effects like notifications.
- **Audit logging stays synchronous** because it's fast (a single transactional insert, typically single-digit milliseconds) and because losing an audit record silently would undermine the product's core compliance pitch — if it were made async and the process crashed mid-request, an audit-relevant request could vanish with no trace. Keeping it in the request path means a failure there is visible immediately (returned as part of request handling) rather than swallowed in a background goroutine.
- **Webhook delivery has none of those constraints** — it's explicitly best-effort notification, not a system of record, so it's the one piece safe to fully detach with retry/backoff (`backoffSchedule` — 1s, 2s, 4s) running in the background.

**What this trades away:**

- A webhook goroutine that's still retrying when the process exits (deploy, restart, crash) is lost — there's no persistence or dead-letter queue for undelivered webhooks yet (tracked in the README's Known Limitations / Roadmap). Graceful shutdown (`cmd/server/main.go`) gives in-flight goroutines a window to finish, but doesn't guarantee delivery.
- Because `Dispatch()` swallows all errors by design, the only visibility into webhook failures today is server logs (`log.Printf("webhook: giving up on alert %s after %d attempts...")`) — there's no dashboard surface for "this webhook has been failing for a week." That's the natural next increment if webhook reliability becomes a real requirement, not a reason to make dispatch synchronous.
