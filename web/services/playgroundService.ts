import { api } from "@/lib/api";

export interface Model {
  id: string;
  name: string;
  provider: string;
}
export interface ChatMessage {
  role: "user" | "assistant";
  content: string;
}

export interface RedactionEvent {
  audit_log_id: string;
  field_type: string;
  occurrences: number;
}

export interface RedactionSummary {
  detected: boolean;
  fields: Record<string, number>;
}

export interface ApiKey {
  id: string;
  name: string;
  key_prefix: string;
}

export const playgroundService = {
  getModels: async (): Promise<Model[]> => {
    const response = await api.get<Model[]>("/models");
    return response.data;
  },

  sendMessage: async (
    apiKey: string,
    model: string,
    messages: ChatMessage[],
  ): Promise<string> => {
    const response = await api.post<{
      choices: { message: { content: string } }[];
    }>(
      "/chat/completions",
      {
        model,
        messages: messages.map((m) => ({ role: m.role, content: m.content })),
      },
      {
        headers: { Authorization: `Bearer ${apiKey}` },
      },
    );

    return response.data.choices?.[0]?.message?.content ?? "";
  },

  getLatestRedaction: async (): Promise<RedactionSummary> => {
    const response = await api.get<{ events: RedactionEvent[] }>(
      "/dashboard/redactions",
    );

    const events = response.data.events ?? [];
    const latest = events[0];

    if (!latest) return { detected: false, fields: {} };

    const fields: Record<string, number> = {};
    events
      .filter((e) => e.audit_log_id === latest.audit_log_id)
      .forEach((e) => {
        fields[e.field_type] = e.occurrences;
      });

    return { detected: true, fields };
  },

  checkHasApiKeys: async (): Promise<boolean> => {
    const response = await api.get<ApiKey[]>("/api-keys");
    return response.data.length > 0;
  },
};
