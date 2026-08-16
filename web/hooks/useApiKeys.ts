import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { apiKeyService } from "@/services/apiKeyService";
import { getErrorMessage } from "@/lib/getErrorMessage";

export interface ApiKey {
  id: string;
  name: string;
  key_prefix: string;
  created_at: string;
}

export interface CreateKeyResponse {
  id: string;
  name: string;
  key_prefix: string;
  raw_key: string;
  created_at: string;
}

export function useApiKeys() {
  const queryClient = useQueryClient();
  const [revealedKey, setRevealedKey] = useState<CreateKeyResponse | null>(
    null,
  );
  const [copied, setCopied] = useState(false);

  const {
    data: keys = [],
    isLoading,
    isError,
    refetch,
  } = useQuery<ApiKey[]>({
    queryKey: ["api-keys"],
    queryFn: apiKeyService.list,
  });

  const createMutation = useMutation({
    mutationFn: apiKeyService.create,
    onSuccess: (data) => {
      setRevealedKey(data);
      setCopied(false);
      queryClient.invalidateQueries({ queryKey: ["api-keys"] });
    },
  });

  const revokeMutation = useMutation({
    mutationFn: apiKeyService.revoke,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["api-keys"] });
    },
  });

  const copyToClipboard = () => {
    if (revealedKey) {
      navigator.clipboard.writeText(revealedKey.raw_key);
      setCopied(true);
      setTimeout(() => setCopied(false), 2200);
    }
  };

  const globalError = createMutation.error
    ? getErrorMessage(createMutation.error)
    : revokeMutation.error
      ? getErrorMessage(revokeMutation.error)
      : "";

  return {
    keys,
    isLoading,
    isError,
    refetch,
    generating: createMutation.isPending,
    revealedKey,
    copied,
    globalError,
    setRevealedKey,
    createKey: createMutation.mutateAsync,
    revokeKey: (id: string) => {
      if (
        confirm(
          "Revoke this key? Any app using it will lose proxy access immediately.",
        )
      ) {
        revokeMutation.mutate(id);
      }
    },
    copyToClipboard,
  };
}
