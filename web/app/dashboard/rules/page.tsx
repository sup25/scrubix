"use client";

import { useState } from "react";
import { useForm, Controller } from "react-hook-form";
import { Check, Shield, Sparkles, X } from "lucide-react";

import { useRedactionRules } from "@/hooks/useRedactionRules";
import Alert from "@/components/feedback/Alert";
import LoadingState from "@/components/LoadingState";
import ErrorState from "@/components/ErrorState";
import { getErrorMessage } from "@/lib/getErrorMessage";

interface FormValues {
  name: string;
  pattern: string;
  replacement: string;
}

export default function RulesPage() {
  const {
    rules,
    isLoading,
    isError,
    globalError,
    creating,
    createRule,
    toggleRule,
    deleteRule,
    generating,
    generatePattern,
    generateError,
  } = useRedactionRules();

  const [formError, setFormError] = useState("");
  const [showGenerate, setShowGenerate] = useState(false);
  const [examplesText, setExamplesText] = useState("");
  const [localGenerateError, setLocalGenerateError] = useState("");

  const { control, handleSubmit, reset, setValue, watch } =
    useForm<FormValues>({
      defaultValues: { name: "", pattern: "", replacement: "" },
    });

  const currentPattern = watch("pattern");

  const onSubmit = async (data: FormValues) => {
    setFormError("");
    try {
      await createRule(data);
      reset();
      setShowGenerate(false);
      setExamplesText("");
    } catch (err) {
      setFormError(getErrorMessage(err, "Failed to create rule"));
    }
  };

  const examples = examplesText
    .split("\n")
    .map((line) => line.trim())
    .filter(Boolean);

  const handleGenerate = async () => {
    setLocalGenerateError("");
    if (examples.length < 2) {
      setLocalGenerateError("Enter at least 2 examples, one per line.");
      return;
    }
    try {
      const pattern = await generatePattern(examples);
      setValue("pattern", pattern);
    } catch {
      // generateError from the hook already reflects this failure
    }
  };

  // Client-side confirmation only — JS regex syntax is close enough to the Go
  // patterns we generate for a quick sanity check, not a substitute for the
  // server-side validation that already happened before this pattern arrived.
  const matchPreview = (() => {
    if (!currentPattern || examples.length === 0) return null;
    try {
      const re = new RegExp(currentPattern);
      return examples.map((ex) => ({ example: ex, matches: re.test(ex) }));
    } catch {
      return null;
    }
  })();

  return (
    <div className="flex flex-col gap-6 max-w-full overflow-hidden">
      {/* Header */}
      <div>
        <h1 className="mb-1 text-[22px] font-semibold tracking-[-0.4px]">
          Redaction Rules
        </h1>
        <p className="text-sm text-muted-foreground">
          Custom regex patterns that redact sensitive text before it reaches the
          LLM. Applied in addition to the 6 built-in patterns.
        </p>
      </div>

      {(globalError || formError) && (
        <Alert
          variant="error"
          title="Action failed"
          message={globalError || formError}
        />
      )}

      {/* Create Rule Form */}
      <div className="rounded-lg border bg-card px-5 py-4">
        <form onSubmit={handleSubmit(onSubmit)} className="flex flex-col gap-3">
          <div className="flex items-center justify-between">
            <label className="text-xs font-medium text-muted-foreground uppercase tracking-widest">
              Add a new rule
            </label>
            <button
              type="button"
              onClick={() => setShowGenerate((v) => !v)}
              className="flex items-center gap-1 text-xs font-medium text-blue-600 hover:underline"
            >
              <Sparkles size={12} />
              {showGenerate ? "Hide" : "Don't know regex? Generate from examples"}
            </button>
          </div>

          {showGenerate && (
            <div className="flex flex-col gap-2 rounded-md border border-dashed bg-muted/30 p-3">
              <p className="text-xs text-muted-foreground">
                Enter 2-5 example values you want redacted, one per line. A
                pattern will be generated and checked against your examples
                before you save it.
              </p>
              <textarea
                value={examplesText}
                onChange={(e) => setExamplesText(e.target.value)}
                placeholder={"EMP-1234\nEMP-5678"}
                rows={3}
                className="w-full rounded-md border bg-background px-3 py-2 text-sm font-mono outline-none focus:ring-2 focus:ring-blue-500/20 placeholder:text-muted-foreground placeholder:font-sans"
              />
              {(localGenerateError || generateError) && (
                <p className="text-xs text-red-600">
                  {localGenerateError || generateError}
                </p>
              )}
              <div className="flex items-center justify-between">
                <button
                  type="button"
                  onClick={handleGenerate}
                  disabled={generating}
                  className="h-8 self-start px-3 rounded-md bg-blue-600 text-xs font-medium text-white hover:bg-blue-700 disabled:opacity-50 transition-colors"
                >
                  {generating ? "Generating..." : "Generate pattern"}
                </button>
                {matchPreview && (
                  <div className="flex flex-wrap gap-2">
                    {matchPreview.map(({ example, matches }) => (
                      <span
                        key={example}
                        className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-mono ${
                          matches
                            ? "bg-green-50 text-green-700"
                            : "bg-red-50 text-red-600"
                        }`}
                      >
                        {matches ? <Check size={10} /> : <X size={10} />}
                        {example}
                      </span>
                    ))}
                  </div>
                )}
              </div>
            </div>
          )}

          <div className="flex flex-col gap-2">
            {/* Row 1 — name + replacement */}
            <div className="flex flex-col sm:flex-row gap-2">
              <Controller
                name="name"
                control={control}
                rules={{ required: true }}
                render={({ field }) => (
                  <input
                    {...field}
                    type="text"
                    placeholder="Rule name  e.g. Passport Number"
                    className="flex-1 h-9 rounded-md border bg-background px-3 text-sm outline-none focus:ring-2 focus:ring-blue-500/20 placeholder:text-muted-foreground min-w-0"
                  />
                )}
              />
              <Controller
                name="replacement"
                control={control}
                rules={{ required: true }}
                render={({ field }) => (
                  <input
                    {...field}
                    type="text"
                    placeholder="Replacement  e.g. [PASSPORT_REDACTED]"
                    className="flex-1 h-9 rounded-md border bg-background px-3 text-sm outline-none focus:ring-2 focus:ring-blue-500/20 placeholder:text-muted-foreground min-w-0"
                  />
                )}
              />
            </div>
            {/* Row 2 — pattern + submit */}
            <div className="flex flex-col sm:flex-row gap-2">
              <Controller
                name="pattern"
                control={control}
                rules={{ required: true }}
                render={({ field }) => (
                  <input
                    {...field}
                    type="text"
                    placeholder="Regex pattern  e.g. \b[A-Z]{2}\d{7}\b"
                    className="flex-1 h-9 rounded-md border bg-background px-3 text-sm font-mono outline-none focus:ring-2 focus:ring-blue-500/20 placeholder:text-muted-foreground placeholder:font-sans min-w-0"
                  />
                )}
              />
              <button
                type="submit"
                disabled={creating}
                className="h-9 px-4 rounded-md bg-blue-600 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50 transition-colors whitespace-nowrap"
              >
                {creating ? "Adding..." : "Add rule"}
              </button>
            </div>
          </div>
        </form>
      </div>

      {/* Rules List */}
      <div className="overflow-hidden rounded-lg border bg-card">
        <div className="flex items-center justify-between border-b bg-muted/50 px-4 py-2.5">
          <span className="text-xs font-medium text-muted-foreground">
            Custom rules
          </span>
          {!isLoading && !isError && (
            <span className="rounded-full bg-muted px-2 py-0.5 text-xs font-medium text-muted-foreground">
              {rules.length} {rules.length === 1 ? "rule" : "rules"}
            </span>
          )}
        </div>

        {isLoading ? (
          <LoadingState
            title="Loading rules"
            description="Fetching your custom redaction rules..."
          />
        ) : isError ? (
          <ErrorState onRetry={() => {}} />
        ) : rules.length === 0 ? (
          <div className="flex flex-col items-center gap-3 py-12 text-center px-4">
            <Shield size={24} className="text-muted-foreground/40" />
            <p className="text-sm text-muted-foreground">
              No custom rules yet.
              <br />
              <span className="text-xs">
                Add one above to start redacting custom patterns.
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
                    <th className="px-4 py-2.5 text-left font-medium">Name</th>
                    <th className="px-4 py-2.5 text-left font-medium">
                      Pattern
                    </th>
                    <th className="px-4 py-2.5 text-left font-medium">
                      Replacement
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
                  {rules.map((rule) => (
                    <tr
                      key={`desktop-${rule.id}`}
                      className="hover:bg-muted/30 transition-colors"
                    >
                      <td className="px-4 py-3 font-medium">{rule.name}</td>
                      <td className="px-4 py-3">
                        <code className="rounded bg-muted px-1.5 py-0.5 text-xs font-mono">
                          {rule.pattern}
                        </code>
                      </td>
                      <td className="px-4 py-3">
                        <code className="rounded bg-muted px-1.5 py-0.5 text-xs font-mono">
                          {rule.replacement}
                        </code>
                      </td>
                      <td className="px-4 py-3">
                        <span
                          className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ${
                            rule.enabled
                              ? "bg-green-50 text-green-700"
                              : "bg-muted text-muted-foreground"
                          }`}
                        >
                          {rule.enabled ? "Active" : "Disabled"}
                        </span>
                      </td>
                      <td className="px-4 py-3">
                        <div className="flex items-center gap-2">
                          <button
                            onClick={() => toggleRule(rule.id, !rule.enabled)}
                            className="text-xs text-blue-600 hover:underline"
                          >
                            {rule.enabled ? "Disable" : "Enable"}
                          </button>
                          <span className="text-muted-foreground">·</span>
                          <button
                            onClick={() => deleteRule(rule.id)}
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
              {rules.map((rule) => (
                <div
                  key={`mobile-${rule.id}`}
                  className="px-4 py-3 flex flex-col gap-1.5"
                >
                  <div className="flex items-center justify-between">
                    <span className="text-sm font-medium">{rule.name}</span>
                    <span
                      className={`inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium ${
                        rule.enabled
                          ? "bg-green-50 text-green-700"
                          : "bg-muted text-muted-foreground"
                      }`}
                    >
                      {rule.enabled ? "Active" : "Disabled"}
                    </span>
                  </div>
                  <code className="text-xs font-mono text-muted-foreground break-all">
                    {rule.pattern}
                  </code>
                  <code className="text-xs font-mono text-muted-foreground">
                    {rule.replacement}
                  </code>
                  <div className="flex items-center gap-3 pt-1">
                    <button
                      onClick={() => toggleRule(rule.id, !rule.enabled)}
                      className="text-xs text-blue-600 hover:underline"
                    >
                      {rule.enabled ? "Disable" : "Enable"}
                    </button>
                    <button
                      onClick={() => deleteRule(rule.id)}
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
