"use client";

import Link from "next/link";
import {
  FlaskConical,
  Key,
  Shield,
  ScrollText,
  ShieldAlert,
  Webhook,
  Settings,
} from "lucide-react";

const features = [
  {
    label: "API Keys",
    href: "/dashboard/keys",
    icon: Key,
    description:
      "Generate the secret key your app uses to authenticate with Scrubix. Shown once at creation — store it somewhere safe.",
  },
  {
    label: "Playground",
    href: "/dashboard/playground",
    icon: FlaskConical,
    description:
      "Paste an API key and send test messages to see redaction happen live, before wiring it into your own app.",
  },
  {
    label: "Rules",
    href: "/dashboard/rules",
    icon: Shield,
    description:
      "Built-in patterns (email, phone, credit card, SSN, etc.) redact automatically. Add your own regex-based rules for anything team-specific.",
  },
  {
    label: "Audit Logs",
    href: "/dashboard/logs",
    icon: ScrollText,
    description:
      "Every request that goes through the proxy — model, tokens, cost, latency, and whether PII was found.",
  },
  {
    label: "Redactions",
    href: "/dashboard/redactions",
    icon: ShieldAlert,
    description:
      "A focused view of just the redaction events: which field types were caught and how often.",
  },
  {
    label: "Webhooks",
    href: "/dashboard/webhooks",
    icon: Webhook,
    description:
      "Get an HMAC-signed HTTP callback whenever PII is redacted, so another system can react in real time.",
  },
  {
    label: "Settings",
    href: "/dashboard/settings",
    icon: Settings,
    description: "Rename your team or change your account password.",
  },
];

export default function GuidePage() {
  return (
    <div className="max-w-[720px]">
      <div className="mb-8">
        <h1 className="mb-1 text-[22px] font-semibold tracking-[-0.4px]">
          Guide
        </h1>
        <p className="text-sm text-muted-foreground">
          How Scrubix works and how to use it, in five minutes.
        </p>
      </div>

      <div className="flex flex-col gap-4">
        {/* Quick start */}
        <div className="rounded-lg border bg-card px-6 py-5">
          <div className="mb-4 font-medium">Quick start</div>
          <ol className="flex flex-col gap-3 text-sm">
            <li className="flex gap-3">
              <span className="flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-blue-600 text-xs font-medium text-white">
                1
              </span>
              <span>
                Create an API key on the{" "}
                <Link
                  href="/dashboard/keys"
                  className="font-medium text-blue-600 underline underline-offset-2"
                >
                  API Keys
                </Link>{" "}
                page. Copy it now — it&apos;s only shown once.
              </span>
            </li>
            <li className="flex gap-3">
              <span className="flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-blue-600 text-xs font-medium text-white">
                2
              </span>
              <span>
                Paste that key into the{" "}
                <Link
                  href="/dashboard/playground"
                  className="font-medium text-blue-600 underline underline-offset-2"
                >
                  Playground
                </Link>{" "}
                and send a message containing an email, phone number, or card
                number to see it get redacted before it reaches the model.
              </span>
            </li>
            <li className="flex gap-3">
              <span className="flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-blue-600 text-xs font-medium text-white">
                3
              </span>
              <span>
                Point your own app at Scrubix instead of calling the LLM
                provider directly (see the snippet below), so real traffic
                gets the same redaction.
              </span>
            </li>
          </ol>
        </div>

        {/* Integrating your app */}
        <div className="rounded-lg border bg-card px-6 py-5">
          <div className="mb-2 font-medium">Integrate your app</div>
          <p className="mb-3 text-sm text-muted-foreground">
            Scrubix speaks the OpenAI chat completions format. Change two
            lines in your existing client — the base URL and the API key —
            everything else stays the same.
          </p>
          <pre className="overflow-x-auto rounded-md border bg-muted/50 px-4 py-3 font-mono text-xs">
{`POST /v1/chat/completions
Authorization: Bearer sk_scrubix_...
Content-Type: application/json

{
  "model": "llama-3.3-70b-versatile",
  "messages": [
    { "role": "user", "content": "my email is jane@company.com" }
  ]
}`}
          </pre>
        </div>

        {/* Feature map */}
        <div className="rounded-lg border bg-card px-6 py-5">
          <div className="mb-4 font-medium">What each page does</div>
          <div className="flex flex-col divide-y">
            {features.map(({ label, href, icon: Icon, description }) => (
              <Link
                key={href}
                href={href}
                className="flex items-start gap-3 py-3 first:pt-0 last:pb-0 hover:opacity-80"
              >
                <div className="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-md bg-blue-50 dark:bg-blue-950">
                  <Icon size={14} className="text-blue-600" />
                </div>
                <div>
                  <div className="text-sm font-medium">{label}</div>
                  <div className="text-sm text-muted-foreground">
                    {description}
                  </div>
                </div>
              </Link>
            ))}
          </div>
        </div>

        {/* Limits */}
        <div className="rounded-lg border bg-card px-6 py-5">
          <div className="mb-2 font-medium">Limits to know about</div>
          <ul className="flex flex-col gap-2 text-sm text-muted-foreground">
            <li>
              <span className="font-medium text-foreground">
                Message length:
              </span>{" "}
              a single message is capped at 32,000 characters. Longer input is
              rejected before it&apos;s scanned or sent to a provider.
            </li>
            <li>
              <span className="font-medium text-foreground">
                Proxy rate limit:
              </span>{" "}
              each team can burst up to 30 requests, sustaining about 5
              requests/sec after that. Going over returns a 429 with a
              Retry-After header.
            </li>
            <li>
              <span className="font-medium text-foreground">
                Login/register rate limit:
              </span>{" "}
              10 attempts burst, refilling slowly — this is brute-force
              protection, not something normal usage will hit.
            </li>
          </ul>
        </div>
      </div>
    </div>
  );
}
