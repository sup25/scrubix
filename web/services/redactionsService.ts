import { RedactionEvent } from "@/components/redactions/type";
import { api } from "@/lib/api";

interface ApiRedactionEvent {
  id: string;
  audit_log_id: string;
  field_type: string;
  occurrences: number;
  model: string;
  provider: string;
  created_at: string;
}

interface ApiResponse {
  events?: ApiRedactionEvent[];
}

export const redactionsService = {
  getRedactions: async (): Promise<RedactionEvent[]> => {
    const response = await api.get<ApiResponse>("/dashboard/redactions");
    const events = response.data.events || [];

    return events.map((e) => ({
      id: e.id,
      auditLogId: e.audit_log_id,
      fieldType: e.field_type,
      occurrences: e.occurrences,
      model: e.model,
      provider: e.provider,
      createdAt: e.created_at,
    }));
  },
};
