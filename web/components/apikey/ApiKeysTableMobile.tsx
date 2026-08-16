"use client";

interface ApiKey {
  id: string;
  name: string;
  key_prefix: string;
  created_at: string;
}

interface ApiKeysTableMobileProps {
  keys: ApiKey[];
  formatDate: (iso: string) => string;
  revokeKey: (id: string) => void;
}

export default function ApiKeysTableMobile({
  keys,
  formatDate,
  revokeKey,
}: ApiKeysTableMobileProps) {
  return (
    <div className="block md:hidden divide-y">
      {keys.map((key) => (
        <div
          key={key.id}
          className="px-4 py-4 flex flex-col gap-3 bg-card hover:bg-muted/30 transition-colors"
        >
          {/* Row 1: name + revoke */}
          <div className="flex items-center justify-between gap-3 min-w-0">
            <span className="flex items-center gap-2 min-w-0">
              <span className="h-1.5 w-1.5 rounded-full bg-green-500 shrink-0" />
              <span className="text-sm font-medium truncate">{key.name}</span>
            </span>
            <button
              onClick={() => revokeKey(key.id)}
              className="shrink-0 rounded-md px-2.5 py-1 text-xs font-medium text-red-500 bg-red-50 hover:bg-red-100 transition-colors dark:bg-red-950/40 dark:hover:bg-red-950/70 dark:text-red-400"
            >
              Revoke
            </button>
          </div>

          {/* Row 2: prefix + created — each in its own column */}
          <div className="grid grid-cols-2 gap-2">
            <div className="flex flex-col gap-1">
              <span className="text-[10px] uppercase font-semibold tracking-wider text-muted-foreground/60">
                Prefix
              </span>
              <code className="inline-block rounded border bg-muted px-1.5 py-0.5 font-mono text-[11px] text-muted-foreground max-w-full truncate">
                {key.key_prefix}•••
              </code>
            </div>

            <div className="flex flex-col gap-1">
              <span className="text-[10px] uppercase font-semibold tracking-wider text-muted-foreground/60">
                Created
              </span>
              <span className="text-xs text-muted-foreground leading-snug">
                {formatDate(key.created_at)}
              </span>
            </div>
          </div>
        </div>
      ))}
    </div>
  );
}
