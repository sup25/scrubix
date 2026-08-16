# Architecture Decision Records

Short records of the tradeoffs behind Scrubix's more interesting design choices — not exhaustive documentation, just the "why," written down before it's forgotten.

- [0001 — Regex-based PII detection instead of an ML/NER model](0001-regex-based-pii-detection.md)
- [0002 — Rate limiter and API-key cache fail open when Redis is unreachable](0002-fail-open-rate-limiting.md)
- [0003 — Audit logging and webhook dispatch are async and never fail the proxied request](0003-async-fire-and-forget-audit-logging.md)
