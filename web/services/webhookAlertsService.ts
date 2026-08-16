import { WebhookAlert } from "@/hooks/useWebhookAlerts";
import { api } from "@/lib/api";

export const webhookAlertsService = {
  list: async (): Promise<WebhookAlert[]> => {
    const res = await api.get("/webhook-alerts");
    return res.data;
  },

  create: async (input: {
    event_type: string;
    url: string;
  }): Promise<WebhookAlert> => {
    const res = await api.post("/webhook-alerts", input);
    return res.data;
  },

  toggle: async (id: string, enabled: boolean): Promise<WebhookAlert> => {
    const res = await api.patch(`/webhook-alerts/${id}`, { enabled });
    return res.data;
  },

  delete: async (id: string): Promise<void> => {
    await api.delete(`/webhook-alerts/${id}`);
  },
};
