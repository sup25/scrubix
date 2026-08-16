import { api } from "@/lib/api";

export interface RecentLog {
  id: string;
  model: string;
  provider: string;
  pii_detected: boolean;
  cost_usd: number;
  created_at: string;
}

export interface DashboardStats {
  totalRequests: number;
  piiDetected: number;
  totalCost: number;
  totalTokens: number;
  recentLogs: RecentLog[];
}

interface ApiResponse {
  total_requests?: number;
  pii_detected?: number;
  total_cost?: string | number;
  tokens_used?: number;
  recent_logs?: RecentLog[];
}

export const statsService = {
  getStats: async (): Promise<DashboardStats> => {
    const response = await api.get<ApiResponse>("/dashboard/stats");
    const data = response.data;

    return {
      totalRequests: data.total_requests || 0,
      piiDetected: data.pii_detected || 0,
      totalCost: parseFloat(String(data.total_cost || "0")),
      totalTokens: data.tokens_used || 0,
      recentLogs: data.recent_logs || [],
    };
  },
};
