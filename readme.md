# Scrubix

[![backend](https://github.com/sup25/scrubix/actions/workflows/backend.yml/badge.svg)](https://github.com/sup25/scrubix/actions/workflows/backend.yml)
[![frontend](https://github.com/sup25/scrubix/actions/workflows/frontend.yml/badge.svg)](https://github.com/sup25/scrubix/actions/workflows/frontend.yml)

A self-hostable, provider-agnostic AI proxy that redacts PII from LLM requests before they ever leave your infrastructure — with full audit logging, multi-tenant auth, Redis-backed caching and rate limiting, and an OpenAI-compatible API.

> **Status:** Portfolio project. Not production software. See [Known Limitations](#known-limitations).

---

## Why

LLM apps routinely send user text — emails, phone numbers, credit cards — straight to a third-party provider. Scrubix sits in between and strips that out first.

```
User types: "my card is 4242 4242 4242 4242"
        │
        ▼
Your app  ──POST──▶  Scrubix (:8080)  ──scans & redacts──▶  LLM provider (Groq)
                            │                                      │
                            ▼                                      │
                     Postgres audit log                            │
                            │                                      │
                            ◀──────────── response ─────────────────
                            │
                            ▼
                     Your app receives the response
                     (OpenAI-compatible shape)
```

Your client code changes **two lines** — `base_url` and `api_key`. Everything else (SDK, method calls, response shape) stays identical to calling a provider directly.

## Features

- **PII scanning & redaction** — regex-based detection across 6 builtin pattern types (email, credit card, phone, SSN, etc.), plus unlimited **custom team-defined redaction rules**, applied to every message before it reaches the LLM
- **Audit logging** — every request and every redaction event is logged to Postgres, queryable from the dashboard
- **Multi-tenant auth** — JWT (httpOnly cookies) for the dashboard, API keys for programmatic/proxy access; every query scoped to `team_id`
- **Redis-backed caching & rate limiting** — API key lookups are cached in Redis, and a Redis-backed token bucket (Lua script) rate limits proxy requests per team. Both degrade gracefully to a warning log if Redis is unreachable at boot — the server still starts and falls back to Postgres-only auth with rate limiting disabled
- **Webhook alerts** — configure a URL to be notified whenever PII is redacted; payloads are signed with HMAC-SHA256 so receivers can verify authenticity, with automatic retry (exponential backoff, up to 4 attempts) if the endpoint is unreachable
- **Provider-agnostic routing** — requests routed by model prefix; Groq and Gemini are live (Gemini activates automatically when `GEMINI_API_KEY` is set), OpenAI/Anthropic are stubbed for future support
- **Streaming support** — SSE passthrough for streaming completions
- **Dashboard** — Next.js app with live stats, audit log viewer, API key management, a custom redaction rules manager, a webhook alerts manager, and a chat playground that shows exactly what got redacted

## Tech Stack

| Layer                 | Choice                                                       |
| --------------------- | ------------------------------------------------------------ |
| Proxy / API           | Go + Gin                                                     |
| Database              | PostgreSQL (`pgx/v5`, `sqlc`, `emit_json_tags: true`)        |
| Cache / rate limiting | Redis (`redis/go-redis/v9`) — live, not a stub               |
| Auth                  | JWT (httpOnly cookie) + API keys                             |
| Frontend              | Next.js 16.2.10 (App Router) + React 19.2.4 + Tailwind CSS 4 |
| Data fetching         | TanStack Query                                               |

---

## Quick Start (Docker)

Requires Docker and Docker Compose.

```bash
git clone https://github.com/<your-username>/scrubix.git
cd scrubix
cp .env.example .env
# Fill in JWT_SECRET and GROQ_API_KEY in .env
docker-compose up --build
```

This starts Postgres, Redis, the Go server (`:8080`), and the Next.js dashboard (`:3000`), and applies the initial migration automatically on first run.

Then:

1. Open **http://localhost:3000/register** and create an account
2. Generate an API key at **http://localhost:3000/dashboard/keys**
3. Try the playground at **http://localhost:3000/dashboard/playground**, or call the API directly (see below)

---

## Manual Local Dev (without Docker)

Requires Go 1.21+, Node 20+, PostgreSQL, and Redis running locally.

```powershell
# 1. Clone and set up env
cp .env.example .env
# Fill in: DATABASE_URL, JWT_SECRET, GROQ_API_KEY

# 2. Apply migrations
psql $env:DATABASE_URL -f migrations/0001_init.up.sql

# 3. Run the Go server (from repo root)
go run ./cmd/server
# Server starts on :8080

# 4. Run the Next.js dashboard (in a separate terminal)
cd web
npm install
npm run dev
# Dashboard at http://localhost:3000
```

### Running Redis locally without full Docker Compose

If you're running the Go server directly with `go run` but still want Redis:

```powershell
docker run -d --name scrubix-redis -p 6379:6379 redis:7-alpine
```

If Redis isn't running, the server will still start — API key lookups fall back to Postgres-only, and rate limiting is disabled. Check the startup log for `"connected to redis"` vs. a fallback warning to confirm which mode you're in.

---

## Example Request

Once you have an API key from the dashboard:

**PowerShell**

```powershell
$scrubixKey = "sk_scrubix_your_raw_key_here"
$chatBody = @{
  model = "openai/gpt-oss-20b"
  messages = @(@{ role = "user"; content = "My email is john@test.com and card is 4242 4242 4242 4242" })
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost:8080/v1/chat/completions" -Method Post `
  -Headers @{ "Authorization" = "Bearer $scrubixKey" } `
  -ContentType "application/json" -Body $chatBody
```

**curl**

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer sk_scrubix_your_raw_key_here" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "openai/gpt-oss-20b",
    "messages": [{"role": "user", "content": "My email is john@test.com and card is 4242 4242 4242 4242"}]
  }'
```

The LLM provider only ever sees:

```
My email is [EMAIL_REDACTED] and card is [CREDIT_CARD_REDACTED]
```

The response comes back in the standard OpenAI chat completion shape, and the redaction event is visible immediately in the dashboard.

---

## Architecture

```
scrubix/
├── cmd/server/main.go        # Entry point — public / JWT / API-key route groups
├── internal/
│   ├── config/                # Env var loading
│   ├── provider/               # Provider interface + router (Groq + Gemini active; OpenAI/Anthropic stubbed)
│   ├── pii/                    # Pattern definitions, redactor, scanner (builtin + custom rules)
│   ├── proxy/                  # Chat completions handler, dashboard queries, SSE streaming, CORS
│   ├── auth/                   # JWT + API key generation/validation, login/register logic
│   ├── authhandler/            # HTTP handlers for register/login/me
│   ├── api_key/                 # API key CRUD handlers
│   ├── redaction_rules/         # Custom redaction rule CRUD (List/Create/Toggle/Delete)
│   ├── webhook/                  # Webhook alert CRUD + async dispatcher (HMAC signing, retry/backoff)
│   ├── audit/                   # Transactional audit + redaction event logging
│   └── cache/                   # Redis client — live, used for API key caching + rate limiting
└── web/                        # Next.js 16 dashboard (Tailwind 4, TanStack Query)
```

**Auth model:** the dashboard (human users) authenticates via a JWT stored in an httpOnly cookie; the proxy API (programmatic clients) authenticates via a Bearer API key. These are two separate route groups and are never mixed.

See [docs/adr](docs/adr) for the reasoning behind a few of the less obvious choices above (regex-based PII detection, fail-open rate limiting, async webhook dispatch).

---

## Testing & CI

- **Backend** — unit tests for PII detection, JWT/API-key/password auth, and the Redis rate limiter (via `miniredis`); integration tests for audit logging and the API-key/redaction-rule/webhook-alert CRUD handlers, run against real Postgres and Redis service containers in CI (`.github/workflows/backend.yml`). `golangci-lint` and `go vet` run on every push.
- **Frontend** — Vitest + React Testing Library + MSW for the password-visibility toggle, auth context, an API service's response mapping, register-form validation, and a TanStack Query hook; `eslint` and `next build` (type-checking) run alongside on every push (`.github/workflows/frontend.yml`).
- Coverage is deliberately scoped to the parts most likely to break silently (a missing-comma SQL bug in the audit logger was caught this way), not exhaustive line coverage.

## Known Limitations

- **Single-user-per-team** — no invite/multi-user flow
- **Custom redaction rules are loaded from the database on every proxy request** — no caching yet; acceptable for portfolio scale, but a short-TTL Redis cache would help at higher volume
- **Webhook deliveries are not persisted** — a delivery attempt log / dead-letter table (to inspect and replay failed deliveries from the dashboard) would be the natural next step, but isn't built; failures are currently only visible in server logs
- **Cost tracking is approximate** — Groq/Gemini pricing constants may drift from actual billing
- **Only Groq and Gemini are active** — OpenAI and Anthropic providers are stubbed in the router but not implemented or registered
- **Retired Llama models are replaced automatically** — Groq shut down `llama-3.1-8b-instant` and `llama-3.3-70b-versatile`, so requests for them run on `openai/gpt-oss-20b` and `openai/gpt-oss-120b`. Responses and audit logs name the model actually used
- **gpt-oss reasoning counts toward `max_tokens`** — below 1024, Scrubix asks for low reasoning effort so the answer isn't cut off. Set `reasoning_effort` in the request to override this
- **The login rate limit is per client address** — forwarding headers are ignored by default, so clients can't spoof their way past it. On Fly.io the address comes from `Fly-Client-IP`; behind any other reverse proxy, set `TRUSTED_PROXIES` to its IPs/CIDRs (comma-separated). Logins made through the dashboard's `/api` rewrite reach the API from the web server's address, so unless that address is trusted they share one limit
- **`Secure` cookie flag follows `ENV`** — set `ENV=production` (with `SameSite=None` for cross-domain deployments) when deploying; defaults to `development` (non-secure) otherwise

## Roadmap

- [x] ~~Redis-backed API key caching~~
- [x] ~~Rate limiting middleware~~
- [x] ~~Custom redaction rules (API + UI)~~
- [x] ~~Webhook alerts on redaction events~~
- [x] ~~Gemini provider~~
- [x] ~~Fly.io deployment~~
- [ ] Webhook delivery log / dead-letter queue (view & replay failed deliveries from the dashboard)
- [ ] OpenAI provider
- [ ] Anthropic provider

---

## License

MIT
