import { useQuery } from "@tanstack/react-query";

import { redactionsService } from "@/services/redactionsService";
import { RedactionEvent } from "@/components/redactions/type";

export function useRedactions() {
  return useQuery<RedactionEvent[]>({
    queryKey: ["dashboard-redactions"],
    queryFn: redactionsService.getRedactions,

    staleTime: 30 * 1000,
  });
}
