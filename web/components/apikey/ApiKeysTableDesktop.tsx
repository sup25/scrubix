"use client";

interface ApiKey {
  id: string;
  name: string;
  key_prefix: string;
  created_at: string;
}

interface ApiKeysTableDesktopProps {
  keys: ApiKey[];
  formatDate: (iso: string) => string;
  revokeKey: (id: string) => void;
}

export default function ApiKeysTableDesktop({
  keys,
  formatDate,
  revokeKey,
}: ApiKeysTableDesktopProps) {
  return (
    <div className="hidden md:block overflow-x-auto">
      <table className="w-full border-collapse">
        <thead>
          <tr className="border-b bg-muted/50">
            {["Name", "Key prefix", "Created", ""].map((h) => (
              <th
                key={h}
                className="px-4 py-2.5 text-left text-xs font-medium text-muted-foreground"
              >
                {h}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {keys.map((key, i) => (
            <tr
              key={key.id}
              className={`transition-colors hover:bg-muted/50 ${
                i !== keys.length - 1 ? "border-b" : ""
              }`}
            >
              <td className="px-4 py-3">
                <span className="flex items-center gap-2">
                  <span className="h-1.5 w-1.5 rounded-full bg-green-500 shrink-0" />
                  <span className="text-sm font-medium">{key.name}</span>
                </span>
              </td>
              <td className="px-4 py-3">
                <code className="rounded border bg-muted px-1.5 py-0.5 font-mono text-xs text-muted-foreground">
                  {key.key_prefix}•••
                </code>
              </td>
              <td className="px-4 py-3 text-xs text-muted-foreground whitespace-nowrap">
                {formatDate(key.created_at)}
              </td>
              <td className="px-4 py-3 text-right">
                <button
                  onClick={() => revokeKey(key.id)}
                  className="rounded-md px-3 py-1.5 text-xs font-medium text-red-500 transition-colors hover:bg-red-50 hover:text-red-700 dark:hover:bg-red-950 dark:hover:text-red-400"
                >
                  Revoke
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
