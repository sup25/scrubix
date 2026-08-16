"use client";

import {
  Send,
  ShieldAlert,
  Shield,
  Loader2,
  TriangleAlert,
} from "lucide-react";
import { usePlayground } from "@/hooks/usePlayground";

export default function PlaygroundPage() {
  const {
    messages,
    input,
    setInput,
    model,
    models,
    isLoadingModels,
    setSelectedModel: setModel,
    loading,
    apiKey,
    setApiKey,
    keyError,
    lastRedaction,
    bottomRef,
    sendMessage,
  } = usePlayground();

  return (
    <div className="flex h-[calc(100vh-80px)] flex-col">
      <div className="mb-6">
        <h1 className="mb-1 text-[22px] font-semibold tracking-[-0.4px]">
          Playground
        </h1>
        <p className="text-sm text-muted-foreground">
          Test PII redaction live, anything you type is scrubbed before reaching
          the LLM
        </p>
      </div>

      <div className="mb-4 flex items-center gap-3 rounded-lg border bg-card px-4 py-3">
        <div className="flex-1">
          <label className="mb-1 block text-xs font-medium text-muted-foreground">
            Your Scrubix API key
          </label>
          <input
            type="password"
            placeholder="sk_scrubix_..."
            value={apiKey ?? ""}
            onChange={(e) => setApiKey(e.target.value)}
            className="w-full bg-transparent text-sm outline-none placeholder:text-muted-foreground/50"
          />
        </div>
        <div className="shrink-0">
          <select
            value={model}
            onChange={(e) => setModel(e.target.value)}
            disabled={isLoadingModels || models.length === 0}
            className="rounded-md border bg-background px-3 py-1.5 text-sm outline-none disabled:cursor-not-allowed disabled:opacity-60"
          >
            {isLoadingModels ? (
              <option>Loading models...</option>
            ) : models.length === 0 ? (
              <option>No models available</option>
            ) : (
              models.map((m) => (
                <option key={m.id} value={m.id}>
                  {m.name}
                </option>
              ))
            )}
          </select>
        </div>
      </div>

      {/* No keys warning */}
      {keyError && (
        <div className="mb-4 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800 flex items-center gap-1 dark:border-amber-800 dark:bg-amber-950 dark:text-amber-300">
          <TriangleAlert size={16} className="mr-2 inline-block" />
          You have no API keys yet. Go to{" "}
          <a href="/dashboard/keys" className="underline">
            API Keys
          </a>{" "}
          to create one, then paste it above.
        </div>
      )}

      <div className="flex-1 overflow-y-auto rounded-xl border bg-card">
        {messages.length === 0 ? (
          <div className="flex h-full flex-col items-center justify-center gap-3 text-center">
            <div className="flex h-12 w-12 items-center justify-center rounded-full bg-blue-50 dark:bg-blue-950">
              <ShieldAlert size={22} className="text-blue-600" />
            </div>
            <div>
              <div className="font-medium">Try typing PII</div>
              <div className="mt-1 text-sm text-muted-foreground">
                e.g. &quot;my email is john@example.com and my card is 4242
                4242 4242 4242&quot;
              </div>
            </div>
          </div>
        ) : (
          <div className="flex flex-col gap-1 p-4">
            {messages.map((m, i) => (
              <div
                key={i}
                className={`flex ${m.role === "user" ? "justify-end" : "justify-start"}`}
              >
                <div
                  className={`max-w-[70%] rounded-2xl px-4 py-2.5 text-sm ${
                    m.role === "user"
                      ? "bg-blue-600 text-white"
                      : "bg-muted text-foreground"
                  }`}
                >
                  {m.content}
                </div>
              </div>
            ))}

            {loading && (
              <div className="flex justify-start">
                <div className="flex items-center gap-2 rounded-2xl bg-muted px-4 py-2.5 text-sm text-muted-foreground">
                  <Loader2 size={14} className="animate-spin" />
                  Thinking...
                </div>
              </div>
            )}

            {/* Redaction badge after last response */}
            {!loading && lastRedaction && (
              <div className="flex justify-start pl-1 pt-1">
                {lastRedaction.detected ? (
                  <div className="flex items-center gap-2 rounded-lg border border-red-200 bg-red-50 px-3 py-1.5 text-xs font-medium text-red-700 dark:border-red-800 dark:bg-red-950 dark:text-red-400">
                    <ShieldAlert size={12} />
                    PII redacted:{" "}
                    {Object.entries(lastRedaction.fields)
                      .map(([k, v]) => `${k} (${v})`)
                      .join(", ")}
                  </div>
                ) : (
                  <div className="flex items-center gap-2 rounded-lg border border-emerald-200 bg-emerald-50 px-3 py-1.5 text-xs font-medium text-emerald-700 dark:border-emerald-800 dark:bg-emerald-950 dark:text-emerald-400">
                    <Shield size={12} />
                    No PII detected
                  </div>
                )}
              </div>
            )}

            <div ref={bottomRef} />
          </div>
        )}
      </div>

      {/* Input bar */}
      <div className="mt-3 flex items-end gap-2">
        <textarea
          rows={1}
          value={input}
          maxLength={32000}
          onChange={(e) => setInput(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && !e.shiftKey) {
              e.preventDefault();
              sendMessage();
            }
          }}
          placeholder="Type a message with PII to test redaction..."
          className="flex-1 resize-none rounded-xl border bg-card px-4 py-3 text-sm outline-none focus:ring-2 focus:ring-blue-500/20 placeholder:text-muted-foreground"
        />
        <button
          onClick={sendMessage}
          disabled={loading || !input.trim() || !apiKey}
          className="flex h-11 w-11 items-center justify-center rounded-xl bg-blue-600 text-white transition-colors hover:bg-blue-700 disabled:opacity-40"
        >
          <Send size={16} />
        </button>
      </div>
    </div>
  );
}
