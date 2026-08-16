"use client";

import { Activity, ShieldAlert, DollarSign, Zap } from "lucide-react";
import { useDashboardStats } from "@/hooks/useDashboardStats";
import StatCard from "../../components/StatCard";
import ErrorState from "../../components/ErrorState";

export default function DashboardPage() {
  const {
    data: stats,
    isLoading: loading,
    isError,
    refetch,
  } = useDashboardStats();

  const dash = "—";

  if (isError) {
    return <ErrorState onRetry={refetch} />;
  }

  return (
    <div>
      <div className="mb-8">
        <h1 className="mb-1 text-[22px] font-semibold tracking-[-0.4px]">
          Overview
        </h1>
        <p className="text-sm text-muted-foreground">
          Real-time usage and compliance summary
        </p>
      </div>

      <div className="mb-10 grid grid-cols-2 gap-3 sm:grid-cols-4 sm:gap-4">
        <StatCard
          label="Total Requests"
          value={
            loading ? dash : (stats?.totalRequests.toLocaleString() ?? "0")
          }
          icon={Activity}
          iconClass="text-blue-600"
          iconBgClass="bg-blue-50 dark:bg-blue-950"
          sub="All time"
        />
        <StatCard
          label="PII Detected"
          value={loading ? dash : (stats?.piiDetected.toLocaleString() ?? "0")}
          icon={ShieldAlert}
          iconClass="text-red-500"
          iconBgClass="bg-red-50 dark:bg-red-950"
          sub="Requests with redactions"
        />
        <StatCard
          label="Total Cost"
          value={loading ? dash : `$${stats?.totalCost.toFixed(4)}`}
          icon={DollarSign}
          iconClass="text-emerald-600"
          iconBgClass="bg-emerald-50 dark:bg-emerald-950"
          sub="Across all providers"
        />
        <StatCard
          label="Tokens Used"
          value={loading ? dash : (stats?.totalTokens.toLocaleString() ?? "0")}
          icon={Zap}
          iconClass="text-amber-500"
          iconBgClass="bg-amber-50 dark:bg-amber-950"
          sub="Prompt + completion"
        />
      </div>

      <div className="rounded-xl border bg-card px-4 py-4 sm:px-6 sm:py-5">
        <div className="mb-4 font-medium">Recent Requests</div>
        {loading ? (
          <div className="py-10 text-center text-sm text-muted-foreground">
            Loading...
          </div>
        ) : !stats?.recentLogs?.length ? (
          <div className="py-10 text-center text-sm text-muted-foreground">
            Recent requests will appear here. Visit Audit Logs to see full
            history.
          </div>
        ) : (
          <div className="divide-y">
            {stats.recentLogs.map((log) => (
              <div
                key={log.id}
                className="flex flex-col gap-1 py-3 text-sm sm:flex-row sm:items-center sm:justify-between"
              >
                <div className="flex items-center gap-2">
                  <span className="rounded bg-muted px-1.5 py-0.5 font-mono text-xs text-muted-foreground">
                    {log.provider}
                  </span>
                  <span className="font-medium">{log.model}</span>
                  {log.pii_detected && (
                    <span className="rounded-full bg-red-50 px-2 py-0.5 text-xs text-red-500 dark:bg-red-950">
                      PII
                    </span>
                  )}
                </div>
                <div className="flex items-center gap-3 text-xs text-muted-foreground">
                  <span>${log.cost_usd.toFixed(4)}</span>
                  <span>{new Date(log.created_at).toLocaleString()}</span>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
