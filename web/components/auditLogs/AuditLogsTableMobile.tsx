"use client";

import { ShieldAlert, Shield } from "lucide-react";
import { LogsTableMobileProps } from "./type";

export default function LogsTableMobile({ logs }: LogsTableMobileProps) {
  return (
    <div className="block md:hidden divide-y">
      {logs.map((log) => (
        <div
          key={log.id}
          className="px-4 py-4 flex flex-col gap-3 bg-card hover:bg-muted/30 transition-colors"
        >
          {/* Row 1: model + status */}
          <div className="flex items-center justify-between gap-2">
            <span className="rounded border bg-muted px-1.5 py-0.5 font-mono text-xs truncate max-w-[60%]">
              {log.model}
            </span>
            <span
              className={`shrink-0 text-xs font-semibold ${
                log.status_code === 200
                  ? "text-green-600 dark:text-green-400"
                  : "text-red-600 dark:text-red-400"
              }`}
            >
              {log.status_code}
            </span>
          </div>

          {/* Row 2: provider + PII badge */}
          <div className="flex items-center justify-between gap-2">
            <span className="text-xs font-medium capitalize text-primary">
              {log.provider}
            </span>
            {log.pii_detected ? (
              <span className="inline-flex items-center gap-1 rounded-full bg-red-100 px-2 py-0.5 text-xs font-medium text-red-600 dark:bg-red-950 dark:text-red-400">
                <ShieldAlert size={11} />
                Redacted
              </span>
            ) : (
              <span className="inline-flex items-center gap-1 rounded-full bg-green-100 px-2 py-0.5 text-xs font-medium text-green-600 dark:bg-green-950 dark:text-green-400">
                <Shield size={11} />
                Clean
              </span>
            )}
          </div>

          {/* Row 3: tokens / cost / latency grid */}
          <div className="grid grid-cols-3 gap-2">
            <div className="flex flex-col gap-0.5">
              <span className="text-[10px] uppercase font-semibold tracking-wider text-muted-foreground/60">
                Tokens
              </span>
              <span className="text-xs text-muted-foreground">
                {log.total_tokens?.toLocaleString() ?? "—"}
              </span>
            </div>
            <div className="flex flex-col gap-0.5">
              <span className="text-[10px] uppercase font-semibold tracking-wider text-muted-foreground/60">
                Cost
              </span>
              <span className="font-mono text-xs">
                ${log.cost_usd.toFixed(6)}
              </span>
            </div>
            <div className="flex flex-col gap-0.5">
              <span className="text-[10px] uppercase font-semibold tracking-wider text-muted-foreground/60">
                Latency
              </span>
              <span className="text-xs text-muted-foreground">
                {log.latency_ms}ms
              </span>
            </div>
          </div>

          {/* Row 4: timestamp */}
          <div className="flex flex-col gap-0.5">
            <span className="text-[10px] uppercase font-semibold tracking-wider text-muted-foreground/60">
              Time
            </span>
            <span className="text-xs text-muted-foreground">
              {new Date(log.created_at).toLocaleString()}
            </span>
          </div>
        </div>
      ))}
    </div>
  );
}
