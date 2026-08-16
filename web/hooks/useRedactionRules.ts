import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { redactionRulesService } from "@/services/redactionRulesService";
import { getErrorMessage } from "@/lib/getErrorMessage";

export interface RedactionRule {
  id: string;
  team_id: string;
  name: string;
  pattern: string;
  replacement: string;
  is_builtin: boolean;
  enabled: boolean;
  created_at: string;
}

export function useRedactionRules() {
  const queryClient = useQueryClient();

  const {
    data: rules = [],
    isLoading,
    isError,
  } = useQuery<RedactionRule[]>({
    queryKey: ["redaction-rules"],
    queryFn: redactionRulesService.list,
  });

  const createMutation = useMutation({
    mutationFn: redactionRulesService.create,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["redaction-rules"] });
    },
  });

  const toggleMutation = useMutation({
    mutationFn: ({ id, enabled }: { id: string; enabled: boolean }) =>
      redactionRulesService.toggle(id, enabled),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["redaction-rules"] });
    },
  });

  const deleteMutation = useMutation({
    mutationFn: redactionRulesService.delete,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["redaction-rules"] });
    },
  });

  const generateMutation = useMutation({
    mutationFn: redactionRulesService.generatePattern,
  });

  const firstError =
    createMutation.error || toggleMutation.error || deleteMutation.error;
  const globalError = firstError ? getErrorMessage(firstError) : "";

  return {
    rules,
    isLoading,
    isError,
    globalError,
    creating: createMutation.isPending,
    createRule: createMutation.mutateAsync,
    generating: generateMutation.isPending,
    generatePattern: generateMutation.mutateAsync,
    generateError: generateMutation.error
      ? getErrorMessage(generateMutation.error)
      : "",
    toggleRule: (id: string, enabled: boolean) =>
      toggleMutation.mutate({ id, enabled }),
    deleteRule: (id: string) => {
      if (
        confirm("Delete this rule? It will no longer redact matching text.")
      ) {
        deleteMutation.mutate(id);
      }
    },
  };
}
