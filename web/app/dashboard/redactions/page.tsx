"use client";

import LoadingState from "@/components/LoadingState";
import { getFieldStyle } from "@/components/redactions/FieldBadge";
import RedactionsTableDesktop from "@/components/redactions/RedactionsTableDesktop";
import RedactionsTableMobile from "@/components/redactions/RedactionsTableMobile";
import { useRedactions } from "@/hooks/useRedactions";

export default function RedactionsPage() {
  const { data: events = [], isLoading } = useRedactions();

  const summary = events.reduce<Record<string, number>>((acc, e) => {
    acc[e.fieldType] = (acc[e.fieldType] || 0) + e.occurrences;
    return acc;
  }, {});

  return (
    <div>
      <div className="mb-8">
        <h1 className="mb-1 text-[22px] font-semibold tracking-[-0.4px]">
          Redaction History
        </h1>
        <p className="text-sm text-muted-foreground">
          PII fields detected and redacted before reaching the LLM
        </p>
      </div>

      {!isLoading && Object.keys(summary).length > 0 && (
        <div className="mb-8 flex flex-wrap gap-3">
          {Object.entries(summary).map(([type, count]) => {
            const style = getFieldStyle(type);
            return (
              <div
                key={type}
                className="min-w-35 rounded-lg border bg-card px-5 py-4"
              >
                <div className="mb-2 text-xs text-muted-foreground capitalize">
                  {type.replace("_", " ")}
                </div>
                <div className={`text-3xl font-semibold ${style.color}`}>
                  {count}
                </div>
                <div className="mt-0.5 text-[11px] text-muted-foreground">
                  occurrences
                </div>
              </div>
            );
          })}
        </div>
      )}

      <div className="overflow-hidden rounded-lg border bg-card">
        {isLoading ? (
          <LoadingState />
        ) : events.length === 0 ? (
          <div className="px-4 py-12 text-center text-sm text-muted-foreground">
            No redactions yet. Send a request containing PII to see it here.
          </div>
        ) : (
          <>
            <RedactionsTableDesktop events={events} />
            <RedactionsTableMobile events={events} />
          </>
        )}
      </div>
    </div>
  );
}
