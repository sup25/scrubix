import { RedactionRule } from "@/hooks/useRedactionRules";
import { api } from "@/lib/api";

export const redactionRulesService = {
  list: async (): Promise<RedactionRule[]> => {
    const res = await api.get("/redaction-rules");
    return res.data;
  },

  create: async (input: {
    name: string;
    pattern: string;
    replacement: string;
  }): Promise<RedactionRule> => {
    const res = await api.post("/redaction-rules", input);
    return res.data;
  },

  toggle: async (id: string, enabled: boolean): Promise<RedactionRule> => {
    const res = await api.patch(`/redaction-rules/${id}`, { enabled });
    return res.data;
  },

  delete: async (id: string): Promise<void> => {
    await api.delete(`/redaction-rules/${id}`);
  },

  generatePattern: async (examples: string[]): Promise<string> => {
    const res = await api.post("/redaction-rules/generate", { examples });
    return res.data.pattern;
  },
};
