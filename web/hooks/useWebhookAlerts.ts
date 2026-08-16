import { webhookAlertsService } from "@/services/webhookAlertsService";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { getErrorMessage } from "@/lib/getErrorMessage";

export interface WebhookAlert {
  id: string;
  team_id: string;
  event_type: string;
  url: string;
  secret: string;
  enabled: boolean;
  created_at: string;
}

export function useWebhookAlerts() {
  const queryClient = useQueryClient();

  const {
    data: alerts = [],
    isLoading,
    isError,
  } = useQuery<WebhookAlert[]>({
    queryKey: ["webhook-alerts"],
    queryFn: webhookAlertsService.list,
  });

  const createMutation = useMutation({
    mutationFn: webhookAlertsService.create,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["webhook-alerts"] });
    },
  });

  const toggleMutation = useMutation({
    mutationFn: ({ id, enabled }: { id: string; enabled: boolean }) =>
      webhookAlertsService.toggle(id, enabled),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["webhook-alerts"] });
    },
  });

  const deleteMutation = useMutation({
    mutationFn: webhookAlertsService.delete,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["webhook-alerts"] });
    },
  });

  const firstError =
    createMutation.error || toggleMutation.error || deleteMutation.error;
  const globalError = firstError ? getErrorMessage(firstError) : "";

  return {
    alerts,
    isLoading,
    isError,
    globalError,
    creating: createMutation.isPending,
    createAlert: createMutation.mutateAsync,
    toggleAlert: (id: string, enabled: boolean) =>
      toggleMutation.mutate({ id, enabled }),
    deleteAlert: (id: string) => {
      if (
        confirm(
          "Delete this webhook? It will stop receiving alerts immediately.",
        )
      ) {
        deleteMutation.mutate(id);
      }
    },
  };
}
