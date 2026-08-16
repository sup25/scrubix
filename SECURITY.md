# Security Policy

Scrubix is a portfolio project (see [readme.md](readme.md)), not audited production software. It's still worth reporting security issues responsibly rather than filing them as public issues, so problems can be fixed before they're widely known.

## Reporting a Vulnerability

Please **do not open a public GitHub issue** for security vulnerabilities. Instead:

- Open a [private security advisory](../../security/advisories/new) on this repository, or
- Email the maintainer directly (see the GitHub profile for contact info).

Include:

- A description of the vulnerability and its potential impact
- Steps to reproduce (a minimal request/config is ideal)
- Affected version/commit

You should get an acknowledgment within a few days. This is a solo-maintained project, so response and fix times aren't guaranteed on any SLA, but reports will be taken seriously and credited unless you ask otherwise.

## Scope

Given the [Known Limitations](readme.md#known-limitations), some things are already tracked and don't need a separate report:

- `Secure` cookie flag depends on `ENV=production` being set correctly at deploy time — this is a deployment configuration responsibility, not a code vulnerability.
- Custom redaction rules and PII patterns are regex-based; regex-based PII detection has known false-negative limits by design (see the ADRs in [docs/adr](docs/adr)).

Things very much in scope: authentication/authorization bypass, API key or JWT handling flaws, SQL injection, PII redaction being silently skipped, webhook signature forgery, and dependency vulnerabilities in code paths actually exercised by the proxy.

## Supported Versions

Only the `main` branch is supported. There are no tagged releases yet.
