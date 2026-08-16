"use client";

import { ShieldAlert, Shield } from "lucide-react";
import { LogsTableDesktopProps } from "./type";

export default function LogsTableDesktop({ logs }: LogsTableDesktopProps) {
  return (
    <div className="hidden md:block overflow-x-auto">
      <table className="w-full border-collapse">
        <thead>
          <tr className="border-b bg-muted/50">
            {[
              "Model",
              "Provider",
              "Tokens",
              "Cost",
              "Latency",
              "PII",
              "Status",
              "Time",
            ].map((h) => (
              <th
                key={h}
                className="whitespace-nowrap px-4 py-2.5 text-left text-xs font-medium text-muted-foreground"
              >
                {h}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {logs.map((log) => (
            <tr
              key={log.id}
              className="border-b transition-colors hover:bg-muted/50"
            >
              <td className="px-4 py-3">
                <span className="rounded border bg-muted px-1.5 py-0.5 font-mono text-xs">
                  {log.model}
                </span>
              </td>
              <td className="px-4 py-3">
                <span className="text-xs font-medium capitalize text-primary">
                  {log.provider}
                </span>
              </td>
              <td className="px-4 py-3 text-sm text-muted-foreground">
                {log.total_tokens?.toLocaleString() ?? "—"}
              </td>
              <td className="px-4 py-3 font-mono text-sm">
                ${log.cost_usd.toFixed(6)}
              </td>
              <td className="px-4 py-3 text-sm text-muted-foreground">
                {log.latency_ms}ms
              </td>
              <td className="px-4 py-3">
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
              </td>
              <td className="px-4 py-3">
                <span
                  className={`text-xs font-medium ${
                    log.status_code === 200
                      ? "text-green-600 dark:text-green-400"
                      : "text-red-600 dark:text-red-400"
                  }`}
                >
                  {log.status_code}
                </span>
              </td>
              <td className="whitespace-nowrap px-4 py-3 text-xs text-muted-foreground">
                {new Date(log.created_at).toLocaleString()}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
