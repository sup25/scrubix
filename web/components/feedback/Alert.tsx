"use client";

import {
  AlertCircle,
  CheckCircle2,
  Info,
  TriangleAlert,
  X,
} from "lucide-react";

type AlertVariant = "error" | "success" | "warning" | "info";

interface AlertProps {
  variant?: AlertVariant;
  message: string;
  title?: string;
  onClose?: () => void;
}

const variants = {
  error: {
    icon: AlertCircle,
    className:
      "border-red-200 bg-red-50 text-red-700 dark:border-red-900 dark:bg-red-950 dark:text-red-400",
  },
  success: {
    icon: CheckCircle2,
    className:
      "border-green-200 bg-green-50 text-green-700 dark:border-green-900 dark:bg-green-950 dark:text-green-400",
  },
  warning: {
    icon: TriangleAlert,
    className:
      "border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-900 dark:bg-amber-950 dark:text-amber-400",
  },
  info: {
    icon: Info,
    className:
      "border-blue-200 bg-blue-50 text-blue-700 dark:border-blue-900 dark:bg-blue-950 dark:text-blue-400",
  },
};

export default function Alert({
  variant = "error",
  message,
  title,
  onClose,
}: AlertProps) {
  const { icon: Icon, className } = variants[variant];

  return (
    <div
      className={`flex items-start gap-3 rounded-lg border px-4 py-3 ${className}`}
    >
      <Icon size={18} className="mt-0.5 shrink-0" />

      <div className="min-w-0 flex-1">
        {title && <p className="mb-1 text-sm font-semibold">{title}</p>}

        <p className="text-sm">{message}</p>
      </div>

      {onClose && (
        <button
          onClick={onClose}
          className="opacity-70 transition-opacity hover:opacity-100"
        >
          <X size={16} />
        </button>
      )}
    </div>
  );
}
