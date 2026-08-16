"use client";

import { useApiLogs } from "@/hooks/useApiLogs";
import ErrorState from "@/components/ErrorState";
import LoadingState from "@/components/LoadingState";
import LogsTableDesktop from "@/components/auditLogs/AuditLogsTableDesktop";
import LogsTableMobile from "@/components/auditLogs/AuditLogsTableMobile";

export default function LogsPage() {
  const { data, isError, isLoading: loading, refetch } = useApiLogs();
  const logs = data ?? [];

  if (isError) {
    return <ErrorState onRetry={refetch} />;
  }

  return (
    <div className="flex flex-col gap-6 max-w-full overflow-hidden">
      {/* Header */}
      <div>
        <h1 className="mb-1 text-[22px] font-semibold tracking-[-0.4px]">
          Audit Logs
        </h1>
        <p className="text-sm text-muted-foreground">
          Every request proxied through Scrubix
        </p>
      </div>

      {/* Logs container */}
      <div className="overflow-hidden rounded-lg border bg-card">
        {/* Container header */}
        <div className="flex items-center justify-between border-b bg-muted/50 px-4 py-2.5">
          <span className="text-xs font-medium text-muted-foreground">
            Requests
          </span>
          {!loading && logs && (
            <span className="rounded-full bg-muted px-2 py-0.5 text-xs font-medium text-muted-foreground">
              {logs.length} {logs.length === 1 ? "entry" : "entries"}
            </span>
          )}
        </div>

        {loading ? (
          <LoadingState
            title="Loading logs"
            description="Fetching your audit log entries..."
          />
        ) : !logs || logs.length === 0 ? (
          <div className="px-4 py-12 text-center text-sm text-muted-foreground">
            No requests yet.{" "}
            <span className="text-xs">
              Send a request to the proxy to see logs here.
            </span>
          </div>
        ) : (
          <>
            <LogsTableDesktop logs={logs} />
            <LogsTableMobile logs={logs} />
          </>
        )}
      </div>
    </div>
  );
}
