"use client";

import { ShieldAlert } from "lucide-react";

export const FIELD_COLORS: Record<string, { color: string; bg: string }> = {
  email: {
    color: "text-blue-600 dark:text-blue-400",
    bg: "bg-blue-50 dark:bg-blue-950",
  },
  phone: {
    color: "text-violet-600 dark:text-violet-400",
    bg: "bg-violet-50 dark:bg-violet-950",
  },
  credit_card: {
    color: "text-red-600 dark:text-red-400",
    bg: "bg-red-50 dark:bg-red-950",
  },
  ssn: {
    color: "text-red-700 dark:text-red-400",
    bg: "bg-red-100 dark:bg-red-950",
  },
  api_key: {
    color: "text-amber-600 dark:text-amber-400",
    bg: "bg-amber-50 dark:bg-amber-950",
  },
};

export function getFieldStyle(type: string) {
  return (
    FIELD_COLORS[type] ?? { color: "text-muted-foreground", bg: "bg-muted" }
  );
}

export function FieldBadge({ type }: { type: string }) {
  const style = getFieldStyle(type);
  return (
    <span
      className={`inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-xs font-medium ${style.color} ${style.bg}`}
    >
      <ShieldAlert size={11} />
      {type.replace("_", " ")}
    </span>
  );
}
