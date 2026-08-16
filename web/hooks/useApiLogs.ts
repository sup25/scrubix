import { useQuery } from "@tanstack/react-query";
import { auditLogService, LogEntry } from "@/services/auditLogService";

export function useApiLogs() {
  return useQuery<LogEntry[]>({
    queryKey: ["api-logs"],
    queryFn: auditLogService.getLogs,
    staleTime: 30 * 1000,
  });
}
