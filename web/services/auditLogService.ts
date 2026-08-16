import { api } from "@/lib/api";

interface RedactedFields {
  api_key?: number;
  credit_card?: number;
  email?: number;
  phone?: number;
  [key: string]: number | undefined;
}

export interface LogEntry {
  id: string;
  team_id: string;
  api_key_id: string;
  provider: string;
  model: string;
  endpoint: string;
  request_id: string;
  pii_detected: boolean;
  redacted_fields: RedactedFields;
  prompt_tokens: number;
  completion_tokens: number;
  total_tokens: number;
  cost_usd: number;
  status_code: number;
  latency_ms: number;
  error_message: string;
  created_at: string;
}

export const auditLogService = {
  getLogs: async (): Promise<LogEntry[]> => {
    const response = await api.get<{ logs: LogEntry[] }>("/dashboard/logs");
    return response.data.logs;
  },
};
