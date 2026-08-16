"use client";

import { useAuth } from "@/lib/AuthContext";

export default function SettingsPage() {
  const { user } = useAuth();

  return (
    <div>
      <div className="mb-8">
        <h1 className="mb-1 text-[22px] font-semibold tracking-[-0.4px]">
          Settings
        </h1>
        <p className="text-sm text-muted-foreground">
          Account and team configuration
        </p>
      </div>

      <div className="flex max-w-[560px] flex-col gap-4">
        {/* Account */}
        <div className="rounded-lg border bg-card px-6 py-5">
          <div className="mb-4 font-medium">Account</div>
          <div className="flex flex-col gap-3">
            <div>
              <div className="mb-1 text-xs text-muted-foreground">Email</div>
              <div className="text-sm">{user?.email ?? "—"}</div>
            </div>
            <div>
              <div className="mb-1 text-xs text-muted-foreground">Role</div>
              <div className="text-sm capitalize">{user?.role ?? "—"}</div>
            </div>
            <div>
              <div className="mb-1 text-xs text-muted-foreground">Team</div>
              <div className="text-sm">{user?.teamName ?? "—"}</div>
            </div>
          </div>
        </div>

        {/* Security */}
        <div className="rounded-lg border bg-card px-6 py-5">
          <div className="mb-2 font-medium">Security</div>
          <p className="text-sm text-muted-foreground">
            Your session is secured via an httpOnly cookie managed by the
            server. It cannot be accessed by JavaScript. Log out to end your
            session.
          </p>
        </div>

        {/* Planned features */}
        <div className="rounded-lg border bg-card px-6 py-5">
          <div className="mb-2 font-medium">Planned</div>
          <div className="flex flex-col gap-2">
            {[
              "Invite team members",
              "Webhook alerts on PII detection",
              "Per-key rate limiting",
              "Custom redaction rules per API key",
              "Export audit logs as CSV",
              "Email reports",
            ].map((f) => (
              <div
                key={f}
                className="flex items-center gap-2 text-sm text-muted-foreground"
              >
                <span className="h-1.5 w-1.5 rounded-full bg-border" />
                {f}
              </div>
            ))}
          </div>
        </div>
      </div>
    </div>
  );
}
