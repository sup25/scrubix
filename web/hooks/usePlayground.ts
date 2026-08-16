import { useEffect, useRef, useState } from "react";
import { useQuery, useMutation } from "@tanstack/react-query";

import {
  ChatMessage,
  playgroundService,
  RedactionSummary,
} from "@/services/playgroundService";

export function usePlayground() {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [input, setInput] = useState("");

  const [apiKey, setApiKey] = useState<string | null>(null);
  const [lastRedaction, setLastRedaction] = useState<RedactionSummary | null>(
    null,
  );

  const bottomRef = useRef<HTMLDivElement>(null);

  // Fetch supported models
  const modelsQuery = useQuery({
    queryKey: ["models"],
    queryFn: playgroundService.getModels,
    staleTime: 5 * 60 * 1000,
  });

  const [selectedModel, setSelectedModel] = useState("");

  const model = selectedModel || modelsQuery.data?.[0]?.id || "";

  // Check whether the user has created any API keys
  const { data: hasApiKeys = true, isLoading: isCheckingKeys } = useQuery({
    queryKey: ["playground-has-keys"],
    queryFn: playgroundService.checkHasApiKeys,

    staleTime: 60 * 1000,
  });

  // Send chat message
  const sendMutation = useMutation({
    mutationFn: ({ key, msgs }: { key: string; msgs: ChatMessage[] }) =>
      playgroundService.sendMessage(key, model, msgs),

    onMutate: ({ msgs }) => {
      setMessages(msgs);
      setInput("");
      setLastRedaction(null);
    },

    onSuccess: async (content) => {
      setMessages((prev) => [
        ...prev,
        {
          role: "assistant",
          content,
        },
      ]);

      // Give async audit logging a moment to complete
      await new Promise((resolve) => setTimeout(resolve, 500));

      try {
        const redaction = await playgroundService.getLatestRedaction();
        setLastRedaction(redaction);
      } catch {
        // Ignore if audit log isn't ready yet
      }
    },

    onError: (err) => {
      const message =
        err instanceof Error
          ? err.message
          : "Network error — is the server running?";

      setMessages((prev) => [
        ...prev,
        {
          role: "assistant",
          content: `Error: ${message}`,
        },
      ]);
    },
  });

  useEffect(() => {
    bottomRef.current?.scrollIntoView({
      behavior: "smooth",
    });
  }, [messages, sendMutation.isPending]);

  const sendMessage = () => {
    if (!input.trim()) return;
    if (sendMutation.isPending) return;
    if (!apiKey) return;

    const userMessage: ChatMessage = {
      role: "user",
      content: input.trim(),
    };

    sendMutation.mutate({
      key: apiKey,
      msgs: [...messages, userMessage],
    });
  };

  return {
    // Models
    models: modelsQuery.data ?? [],
    isLoadingModels: modelsQuery.isLoading,

    // Chat
    messages,
    input,
    setInput,
    sendMessage,

    // Model
    model,
    setSelectedModel,

    // API Key
    apiKey,
    setApiKey,
    keyError: !isCheckingKeys && !hasApiKeys,

    // Loading
    loading: sendMutation.isPending,

    // Redaction
    lastRedaction,

    // UI
    bottomRef,
  };
}
