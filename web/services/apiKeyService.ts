import { api } from "@/lib/api";
import { ApiKey, CreateKeyResponse } from "@/hooks/useApiKeys";

export const apiKeyService = {
  list: async (): Promise<ApiKey[]> => {
    const res = await api.get("/api-keys");
    return res.data;
  },

  create: async (name: string): Promise<CreateKeyResponse> => {
    const res = await api.post("/api-keys", { name });
    return res.data;
  },

  revoke: async (id: string): Promise<void> => {
    await api.delete(`/api-keys/${id}`);
  },
};
