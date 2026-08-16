"use client";

import { FieldBadge } from "./FieldBadge";
import { RedactionsTableProps } from "./type";

export default function RedactionsTableDesktop({
  events,
}: RedactionsTableProps) {
  return (
    <div className="hidden md:block overflow-x-auto">
      <table className="w-full border-collapse">
        <thead>
          <tr className="border-b bg-muted/50">
            {["Field Type", "Occurrences", "Model", "Provider", "Time"].map(
              (h) => (
                <th
                  key={h}
                  className="whitespace-nowrap px-4 py-2.5 text-left text-xs font-medium text-muted-foreground"
                >
                  {h}
                </th>
              ),
            )}
          </tr>
        </thead>
        <tbody>
          {events.map((e) => (
            <tr
              key={e.id}
              className="border-b transition-colors hover:bg-muted/50"
            >
              <td className="px-4 py-3">
                <FieldBadge type={e.fieldType} />
              </td>
              <td className="px-4 py-3 text-sm font-semibold">
                {e.occurrences}
              </td>
              <td className="px-4 py-3">
                <span className="rounded border bg-muted px-1.5 py-0.5 font-mono text-xs">
                  {e.model}
                </span>
              </td>
              <td className="px-4 py-3">
                <span className="text-xs font-medium capitalize text-primary">
                  {e.provider}
                </span>
              </td>
              <td className="whitespace-nowrap px-4 py-3 text-xs text-muted-foreground">
                {new Date(e.createdAt).toLocaleString()}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
