"use client";

import { useForm, Controller } from "react-hook-form";
import { KeyRound } from "lucide-react";

import { FormatDate } from "@/utils/formatDate";
import { useApiKeys } from "@/hooks/useApiKeys";
import Alert from "@/components/feedback/Alert";
import RevealedKey from "@/components/apikey/RevealedKey";
import LoadingState from "@/components/LoadingState";
import ErrorState from "@/components/ErrorState";
import ApiKeysTableDesktop from "@/components/apikey/ApiKeysTableDesktop";
import ApiKeysTableMobile from "@/components/apikey/ApiKeysTableMobile";

interface FormValues {
  keyName: string;
}

export default function DashboardKeyPage() {
  const {
    keys,
    isLoading,
    isError,
    refetch,
    generating,
    revealedKey,
    copied,
    globalError,
    setRevealedKey,
    createKey,
    revokeKey,
    copyToClipboard,
  } = useApiKeys();

  const { control, handleSubmit, reset } = useForm<FormValues>({
    defaultValues: { keyName: "" },
  });

  const onSubmit = async (data: FormValues) => {
    if (!data.keyName.trim()) return;
    await createKey(data.keyName);
    reset();
  };

  return (
    <div className="flex flex-col gap-6 max-w-full overflow-hidden">
      {/* Header */}
      <div>
        <h1 className="mb-1 text-[22px] font-semibold tracking-[-0.4px]">
          API Keys
        </h1>
        <p className="text-sm text-muted-foreground">
          Secret keys that authorize apps to proxy through Scrubix and redact
          PII. Store them somewhere safe, they won&apos;t be shown again.
        </p>
      </div>

      {globalError && (
        <Alert variant="error" title="Action failed" message={globalError} />
      )}

      {revealedKey && (
        <RevealedKey
          copyToClipboard={copyToClipboard}
          revealedKey={revealedKey}
          setRevealedKey={setRevealedKey}
          copied={copied}
        />
      )}

      {/* Create Key Form */}
      <div className="rounded-lg border bg-card px-5 py-4">
        <form onSubmit={handleSubmit(onSubmit)} className="flex flex-col gap-3">
          <label className="text-xs font-medium text-muted-foreground uppercase tracking-widest">
            Create a new key
          </label>
          <div className="flex flex-col sm:flex-row gap-2">
            <Controller
              name="keyName"
              control={control}
              render={({ field }) => (
                <input
                  {...field}
                  type="text"
                  placeholder="e.g. Production API server"
                  className="flex-1 h-9 rounded-md border bg-background px-3 text-sm outline-none focus:ring-2 focus:ring-blue-500/20 placeholder:text-muted-foreground min-w-0"
                />
              )}
            />
            <button
              type="submit"
              disabled={generating}
              className="h-9 px-4 rounded-md bg-blue-600 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50 transition-colors whitespace-nowrap"
            >
              {generating ? "Generating..." : "Generate key"}
            </button>
          </div>
        </form>
      </div>

      {/* Keys List */}
      <div className="overflow-hidden rounded-lg border bg-card">
        <div className="flex items-center justify-between border-b bg-muted/50 px-4 py-2.5">
          <span className="text-xs font-medium text-muted-foreground">
            Active keys
          </span>
          {!isLoading && !isError && (
            <span className="rounded-full bg-muted px-2 py-0.5 text-xs font-medium text-muted-foreground">
              {keys.length} {keys.length === 1 ? "key" : "keys"}
            </span>
          )}
        </div>

        {isLoading ? (
          <LoadingState
            title="Loading API keys"
            description="Fetching your active API keys..."
          />
        ) : isError ? (
          <ErrorState onRetry={refetch} />
        ) : keys.length === 0 ? (
          <div className="flex flex-col items-center gap-3 py-12 text-center px-4">
            <KeyRound size={24} className="text-muted-foreground/40" />
            <p className="text-sm text-muted-foreground">
              No active keys.
              <br />
              <span className="text-xs">
                Generate one above to start proxying requests.
              </span>
            </p>
          </div>
        ) : (
          <>
            <ApiKeysTableDesktop
              keys={keys}
              formatDate={FormatDate}
              revokeKey={revokeKey}
            />
            <ApiKeysTableMobile
              keys={keys}
              formatDate={FormatDate}
              revokeKey={revokeKey}
            />
          </>
        )}
      </div>
    </div>
  );
}
