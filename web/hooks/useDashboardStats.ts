import { useQuery } from "@tanstack/react-query";
import { statsService, DashboardStats } from "@/services/statsService";

export function useDashboardStats() {
  return useQuery<DashboardStats>({
    queryKey: ["dashboard-stats"],
    queryFn: statsService.getStats,
    staleTime: 30 * 1000,
  });
}
