"use client";

import { FieldBadge } from "./FieldBadge";
import { RedactionsTableProps } from "./type";

export default function RedactionsTableMobile({
  events,
}: RedactionsTableProps) {
  return (
    <div className="divide-y md:hidden">
      {events.map((e) => (
        <div
          key={e.id}
          className="flex items-start justify-between gap-3 px-4 py-3"
        >
          <div className="min-w-0 space-y-1.5">
            <FieldBadge type={e.fieldType} />
            <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
              <span className="rounded border bg-muted px-1.5 py-0.5 font-mono">
                {e.model}
              </span>
              <span className="font-medium capitalize text-primary">
                {e.provider}
              </span>
            </div>
            <div className="text-[11px] text-muted-foreground">
              {new Date(e.createdAt).toLocaleString()}
            </div>
          </div>
          <div className="shrink-0 text-sm font-semibold">{e.occurrences}</div>
        </div>
      ))}
    </div>
  );
}
