# 1. Regex-based PII detection instead of an ML/NER model

## Status

Accepted

## Context

Scrubix sits directly in the request path between the client and the LLM provider (`internal/pii`), so every scan adds latency to every chat completion. Two broad approaches exist for detecting PII in free text:

1. **Pattern-based** — regexes for structured, format-constrained PII (email, credit card, SSN, phone, API keys, bearer tokens).
2. **Model-based (NER)** — a named-entity-recognition model that can catch unstructured PII (names, addresses, free-text descriptions of a person) that no regex can express.

## Decision

Use regex patterns (`internal/pii/patterns.go`) as the only detection mechanism, plus unlimited custom team-defined regex rules (`internal/redaction_rules`).

## Consequences

**Why this was the right tradeoff here:**

- **Latency and cost**: a regex pass over a chat message is sub-millisecond and needs no additional inference call, no GPU, no separate model-serving cost. An NER model would add a network hop (or in-process model load) to every single proxied request.
- **Determinism and auditability**: a regex match is either right or wrong for a given input, every time. It's trivial to unit test (see `internal/pii/redactor_test.go`) and trivial to explain in an audit log ("field_type: email, occurrences: 2"). A model's confidence-scored output is harder to test exhaustively and harder to explain to a customer asking "why was this redacted?".
- **Self-hostability**: the project's whole premise is "no PII ever leaves your infrastructure." Bundling a full NER model would either mean shipping model weights (large image, slower cold starts) or calling out to a third-party NLP API — which defeats the purpose for exactly the customers most likely to want this tool.
- **Customization**: the custom-rules feature lets a team add a `PATIENT-\d{6}`-style regex for their own domain-specific identifiers in seconds, with no retraining step.

**What this gives up, on purpose:**

- No coverage for unstructured PII — a sentence like "my manager Sarah Chen lives on Maple Street" won't be caught by any of these patterns. A team with that requirement would need to layer an NER-based redaction step in front of or alongside Scrubix.
- False negatives are possible for PII in non-standard formats (e.g. a credit card number split across a sentence, an SSN written with spaces instead of dashes). The pattern set trades recall for predictability and speed.

If unstructured-PII coverage becomes a hard requirement, the natural next step is an optional secondary pass — not a replacement — since regex will always be faster and cheaper for the structured cases it already handles well.
