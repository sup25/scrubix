import Link from "next/link";
import {
  Zap,
  ShieldAlert,
  ScrollText,
  KeyRound,
  Webhook,
  Gauge,
  ArrowRight,
  Check,
} from "lucide-react";

const features = [
  {
    icon: ShieldAlert,
    title: "PII scanning & redaction",
    desc: "Regex-based detection across 6 builtin pattern types — email, credit card, phone, SSN, and more — plus unlimited custom team-defined rules.",
  },
  {
    icon: ScrollText,
    title: "Audit logging",
    desc: "Every request and every redaction event is logged to Postgres and queryable from the dashboard.",
  },
  {
    icon: KeyRound,
    title: "Multi-tenant auth",
    desc: "JWT cookies for the dashboard, API keys for programmatic access — every query scoped to your team.",
  },
  {
    icon: Gauge,
    title: "Redis caching & rate limiting",
    desc: "API key lookups are cached and proxy requests are rate limited with a Redis-backed token bucket. Degrades gracefully if Redis is unreachable.",
  },
  {
    icon: Webhook,
    title: "Webhook alerts",
    desc: "Get notified whenever PII is redacted. Payloads are HMAC-signed with automatic retry and backoff.",
  },
  {
    icon: Zap,
    title: "Provider-agnostic routing",
    desc: "Requests routed by model prefix. Change two lines — base_url and api_key — everything else stays the same.",
  },
];

export default function Home() {
  return (
    <div className="flex flex-col bg-white">
      {/* First screen: nav + hero, locked to the viewport so nothing below peeks through until scrolled */}
      <div className="flex min-h-screen flex-col">
        {/* Nav */}
        <header className="border-b border-gray-200">
          <div className="mx-auto flex max-w-6xl items-center justify-between px-4 py-3 sm:px-6 sm:py-4">
            <div className="flex items-center gap-2">
              <div className="flex h-7 w-7 items-center justify-center rounded-md bg-blue-600">
                <Zap size={15} color="white" fill="white" />
              </div>
              <span className="text-[15px] font-semibold tracking-[-0.3px] text-gray-900">
                Scrubix
              </span>
            </div>

            <nav className="flex items-center gap-1 sm:gap-3">
              <Link
                href="/login"
                className="rounded-md px-2.5 py-2 text-sm font-medium text-gray-600 hover:text-gray-900 sm:px-3"
              >
                Log in
              </Link>
              <Link
                href="/register"
                className="rounded-md bg-gray-900 px-3 py-2 text-sm font-medium text-white hover:bg-gray-800 sm:px-4"
              >
                Get started
              </Link>
            </nav>
          </div>
        </header>

        {/* Hero */}
        <section className="mx-auto flex w-full max-w-6xl flex-1 flex-col justify-center px-4 py-8 sm:px-6 sm:py-10">
          <div className="mx-auto max-w-2xl text-center">
            <h1 className="text-3xl font-semibold tracking-tight text-gray-900 sm:text-4xl md:text-5xl">
              Strip PII from every LLM request before it leaves your
              infrastructure
            </h1>
            <p className="mt-4 text-base leading-7 text-gray-500 sm:mt-5 sm:text-lg sm:leading-8">
              Scrubix sits between your app and your LLM provider, redacting
              emails, phone numbers, credit cards, and more — with full audit
              logging and an OpenAI-compatible API.
            </p>
            <div className="mt-6 flex flex-col items-center justify-center gap-3 sm:mt-8 sm:flex-row">
              <Link
                href="/register"
                className="flex w-full items-center justify-center gap-2 rounded-md bg-gray-900 px-5 py-3 text-sm font-medium text-white hover:bg-gray-800 sm:w-auto"
              >
                Create a free account
                <ArrowRight size={16} />
              </Link>
              <Link
                href="/login"
                className="w-full rounded-md border border-gray-300 px-5 py-3 text-sm font-medium text-gray-700 hover:bg-gray-50 sm:w-auto"
              >
                Log in
              </Link>
            </div>
          </div>

          {/* Request flow */}
          <div className="mx-auto mt-8 w-full max-w-3xl rounded-lg border border-gray-200 bg-gray-50 p-4 font-mono text-xs sm:mt-12 sm:p-6 sm:text-sm">
            <div className="text-gray-500">
              User types:{" "}
              <span className="text-gray-900">
                &quot;my card is 4242 4242 4242 4242&quot;
              </span>
            </div>
            <div className="my-3 flex flex-wrap items-center gap-2 text-[11px] text-gray-400 sm:text-xs">
              <span className="rounded bg-white px-2 py-1 shadow-sm">
                Your app
              </span>
              <ArrowRight size={14} />
              <span className="rounded bg-blue-50 px-2 py-1 font-semibold text-blue-600 shadow-sm">
                Scrubix
              </span>
              <ArrowRight size={14} />
              <span className="rounded bg-white px-2 py-1 shadow-sm">
                LLM provider
              </span>
            </div>
            <div className="text-gray-500">
              Provider receives:{" "}
              <span className="text-gray-900">
                &quot;my card is [CREDIT_CARD_REDACTED]&quot;
              </span>
            </div>
          </div>
        </section>
      </div>

      {/* Features */}
      <section className="border-t border-gray-200 bg-gray-50 py-20">
        <div className="mx-auto max-w-6xl px-6">
          <div className="mx-auto max-w-xl text-center">
            <h2 className="text-2xl font-semibold tracking-tight text-gray-900 sm:text-3xl">
              Everything you need to run PII redaction in production
            </h2>
          </div>

          <div className="mt-12 grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-3">
            {features.map(({ icon: Icon, title, desc }) => (
              <div
                key={title}
                className="rounded-xl border border-gray-200 bg-white p-6"
              >
                <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-blue-50">
                  <Icon size={18} className="text-blue-600" />
                </div>
                <h3 className="mt-4 text-sm font-semibold text-gray-900">
                  {title}
                </h3>
                <p className="mt-2 text-sm leading-6 text-gray-500">{desc}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Two-line integration */}
      <section className="py-20">
        <div className="mx-auto max-w-3xl px-6 text-center">
          <h2 className="text-2xl font-semibold tracking-tight text-gray-900 sm:text-3xl">
            Drop-in for your existing SDK
          </h2>
          <p className="mt-3 text-gray-500">
            Your client code changes two lines — base_url and api_key.
            Everything else stays identical to calling a provider directly.
          </p>
          <ul className="mx-auto mt-8 flex max-w-sm flex-col gap-3 text-left text-sm text-gray-700">
            {[
              "OpenAI-compatible chat completions API",
              "Streaming support (SSE passthrough)",
              "Dashboard with live stats & redaction rules",
            ].map((item) => (
              <li key={item} className="flex items-center gap-2">
                <Check size={16} className="shrink-0 text-blue-600" />
                {item}
              </li>
            ))}
          </ul>
        </div>
      </section>

      {/* Footer */}
      <footer className="border-t border-gray-200 py-8">
        <div className="mx-auto flex max-w-6xl flex-col items-center justify-between gap-3 px-6 text-sm text-gray-400 sm:flex-row">
          <span>Scrubix — portfolio project, not production software.</span>
          <span>Go + Gin · Postgres · Redis · Next.js</span>
        </div>
      </footer>
    </div>
  );
}
