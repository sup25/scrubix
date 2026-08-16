"use client";

import { useState } from "react";
import { useForm, Controller } from "react-hook-form";
import { Webhook, Copy, Check } from "lucide-react";

import { useWebhookAlerts } from "@/hooks/useWebhookAlerts";
import Alert from "@/components/feedback/Alert";
import LoadingState from "@/components/LoadingState";
import ErrorState from "@/components/ErrorState";
import { getErrorMessage } from "@/lib/getErrorMessage";

interface FormValues {
  event_type: string;
  url: string;
}

// Only event type wired up on the backend today. Add new options here as
// new event types are added server-side (internal/webhook/events.go).
const EVENT_TYPES = [{ value: "pii_detected", label: "PII Detected" }];

export default function WebhooksPage() {
  const {
    alerts,
    isLoading,
    isError,
    globalError,
    creating,
    createAlert,
    toggleAlert,
    deleteAlert,
  } = useWebhookAlerts();

  const [formError, setFormError] = useState("");
  // Holds the one-time secret right after creation — never re-fetchable
  // after this, since the API masks it on every subsequent List call.
  const [revealedSecret, setRevealedSecret] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);

  const { control, handleSubmit, reset } = useForm<FormValues>({
    defaultValues: { event_type: "pii_detected", url: "" },
  });

  const onSubmit = async (data: FormValues) => {
    setFormError("");
    try {
      const created = await createAlert(data);
      setRevealedSecret(created.secret);
      setCopied(false);
      reset({ event_type: "pii_detected", url: "" });
    } catch (err) {
      setFormError(getErrorMessage(err, "Failed to create webhook"));
    }
  };

  const copySecret = () => {
    if (!revealedSecret) return;
    navigator.clipboard.writeText(revealedSecret);
    setCopied(true);
  };

  return (
    <div className="flex flex-col gap-6 max-w-full overflow-hidden">
      {/* Header */}
      <div>
        <h1 className="mb-1 text-[22px] font-semibold tracking-[-0.4px]">
          Webhook Alerts
        </h1>
        <p className="text-sm text-muted-foreground">
          Get notified at a URL of your choice whenever PII is redacted.
          Payloads are signed with HMAC-SHA256 so you can verify they came from
          Scrubix.
        </p>
      </div>

      {(globalError || formError) && (
        <Alert
          variant="error"
          title="Action failed"
          message={globalError || formError}
        />
      )}

      {/* One-time secret reveal — shown only immediately after creation */}
      {revealedSecret && (
        <div className="rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 flex flex-col gap-2">
          <p className="text-sm font-medium text-amber-900">
            Copy your signing secret now — it won&apos;t be shown again.
          </p>
          <div className="flex items-center gap-2">
            <code className="flex-1 rounded bg-white border px-2 py-1.5 text-xs font-mono break-all">
              {revealedSecret}
            </code>
            <button
              onClick={copySecret}
              className="flex items-center gap-1 h-8 px-3 rounded-md bg-amber-600 text-xs font-medium text-white hover:bg-amber-700 transition-colors whitespace-nowrap"
            >
              {copied ? <Check size={14} /> : <Copy size={14} />}
              {copied ? "Copied" : "Copy"}
            </button>
          </div>
          <button
            onClick={() => setRevealedSecret(null)}
            className="self-start text-xs text-amber-700 hover:underline"
          >
            I&apos;ve saved it, dismiss
          </button>
        </div>
      )}

      {/* Create Webhook Form */}
      <div className="rounded-lg border bg-card px-5 py-4">
        <form onSubmit={handleSubmit(onSubmit)} className="flex flex-col gap-3">
          <label className="text-xs font-medium text-muted-foreground uppercase tracking-widest">
            Add a new webhook
          </label>
          <div className="flex flex-col sm:flex-row gap-2">
            <Controller
              name="event_type"
              control={control}
              render={({ field }) => (
                <select
                  {...field}
                  className="h-9 rounded-md border bg-background px-3 text-sm outline-none focus:ring-2 focus:ring-blue-500/20 sm:w-48"
                >
                  {EVENT_TYPES.map((et) => (
                    <option key={et.value} value={et.value}>
                      {et.label}
                    </option>
                  ))}
                </select>
              )}
            />
            <Controller
              name="url"
              control={control}
              rules={{ required: true }}
              render={({ field }) => (
                <input
                  {...field}
                  type="url"
                  placeholder="https://your-endpoint.example.com/webhook"
                  className="flex-1 h-9 rounded-md border bg-background px-3 text-sm outline-none focus:ring-2 focus:ring-blue-500/20 placeholder:text-muted-foreground min-w-0"
                />
              )}
            />
            <button
              type="submit"
              disabled={creating}
              className="h-9 px-4 rounded-md bg-blue-600 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50 transition-colors whitespace-nowrap"
            >
              {creating ? "Adding..." : "Add webhook"}
            </button>
          </div>
        </form>
      </div>

      {/* Webhooks List */}
      <div className="overflow-hidden rounded-lg border bg-card">
        <div className="flex items-center justify-between border-b bg-muted/50 px-4 py-2.5">
          <span className="text-xs font-medium text-muted-foreground">
            Configured webhooks
          </span>
          {!isLoading && !isError && (
            <span className="rounded-full bg-muted px-2 py-0.5 text-xs font-medium text-muted-foreground">
              {alerts.length} {alerts.length === 1 ? "webhook" : "webhooks"}
            </span>
          )}
        </div>

        {isLoading ? (
          <LoadingState
            title="Loading webhooks"
            description="Fetching your configured webhook alerts..."
          />
        ) : isError ? (
          <ErrorState onRetry={() => {}} />
        ) : alerts.length === 0 ? (
          <div className="flex flex-col items-center gap-3 py-12 text-center px-4">
            <Webhook size={24} className="text-muted-foreground/40" />
            <p className="text-sm text-muted-foreground">
              No webhooks configured yet.
              <br />
              <span className="text-xs">
                Add one above to get alerted when PII is redacted.
              </span>
            </p>
          </div>
        ) : (
          <>
            {/* Desktop table */}
            <div className="hidden md:block overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-xs text-muted-foreground">
                    <th className="px-4 py-2.5 text-left font-medium">Event</th>
                    <th className="px-4 py-2.5 text-left font-medium">URL</th>
                    <th className="px-4 py-2.5 text-left font-medium">
                      Secret
                    </th>
                    <th className="px-4 py-2.5 text-left font-medium">
                      Status
                    </th>
                    <th className="px-4 py-2.5 text-left font-medium">
                      Actions
                    </th>
                  </tr>
                </thead>
                <tbody className="divide-y">
                  {alerts.map((alert) => (
                    <tr
                      key={`desktop-${alert.id}`}
                      className="hover:bg-muted/30 transition-colors"
                    >
                      <td className="px-4 py-3 font-medium">
                        {alert.event_type}
                      </td>
                      <td className="px-4 py-3 max-w-[240px] truncate">
                        <code className="rounded bg-muted px-1.5 py-0.5 text-xs font-mono">
                          {alert.url}
                        </code>
                      </td>
                      <td className="px-4 py-3">
                        <code className="rounded bg-muted px-1.5 py-0.5 text-xs font-mono">
                          {alert.secret}
                        </code>
                      </td>
                      <td className="px-4 py-3">
                        <span
                          className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ${
                            alert.enabled
                              ? "bg-green-50 text-green-700"
                              : "bg-muted text-muted-foreground"
                          }`}
                        >
                          {alert.enabled ? "Active" : "Disabled"}
                        </span>
                      </td>
                      <td className="px-4 py-3">
                        <div className="flex items-center gap-2">
                          <button
                            onClick={() =>
                              toggleAlert(alert.id, !alert.enabled)
                            }
                            className="text-xs text-blue-600 hover:underline"
                          >
                            {alert.enabled ? "Disable" : "Enable"}
                          </button>
                          <span className="text-muted-foreground">·</span>
                          <button
                            onClick={() => deleteAlert(alert.id)}
                            className="text-xs text-red-500 hover:underline"
                          >
                            Delete
                          </button>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            {/* Mobile cards */}
            <div className="md:hidden divide-y">
              {alerts.map((alert) => (
                <div
                  key={`mobile-${alert.id}`}
                  className="px-4 py-3 flex flex-col gap-1.5"
                >
                  <div className="flex items-center justify-between">
                    <span className="text-sm font-medium">
                      {alert.event_type}
                    </span>
                    <span
                      className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ${
                        alert.enabled
                          ? "bg-green-50 text-green-700"
                          : "bg-muted text-muted-foreground"
                      }`}
                    >
                      {alert.enabled ? "Active" : "Disabled"}
                    </span>
                  </div>
                  <code className="text-xs font-mono text-muted-foreground break-all">
                    {alert.url}
                  </code>
                  <code className="text-xs font-mono text-muted-foreground">
                    {alert.secret}
                  </code>
                  <div className="flex items-center gap-3 pt-1">
                    <button
                      onClick={() => toggleAlert(alert.id, !alert.enabled)}
                      className="text-xs text-blue-600 hover:underline"
                    >
                      {alert.enabled ? "Disable" : "Enable"}
                    </button>
                    <button
                      onClick={() => deleteAlert(alert.id)}
                      className="text-xs text-red-500 hover:underline"
                    >
                      Delete
                    </button>
                  </div>
                </div>
              ))}
            </div>
          </>
        )}
      </div>
    </div>
  );
}
