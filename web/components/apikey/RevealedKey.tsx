import Alert from "../feedback/Alert";
import { CreateKeyResponse } from "@/hooks/useApiKeys";
import { Check, Copy } from "lucide-react";
import { Dispatch, SetStateAction } from "react";

interface RevealedKeyProps {
  copyToClipboard: () => void;
  setRevealedKey: Dispatch<SetStateAction<CreateKeyResponse | null>>;
  revealedKey: CreateKeyResponse;
  copied: boolean;
}

export default function RevealedKey({
  copyToClipboard,
  setRevealedKey,
  revealedKey,
  copied,
}: RevealedKeyProps) {
  return (
    <div className="overflow-hidden rounded-lg border border-amber-200 bg-amber-50 dark:border-amber-800 dark:bg-amber-950/30">
      <div className="flex items-center gap-2 border-b border-amber-200 bg-amber-100/60 px-4 py-3 dark:border-amber-800 dark:bg-amber-900/20">
        <Alert
          variant="info"
          title="Copy your secret key now"
          message=" This key won't be shown again. Save it somewhere you trust before
              closing this banner."
        />
      </div>
      <div className="flex flex-col gap-3 px-4 py-4">
        <div className="flex flex-col sm:flex-row gap-2 rounded-md border bg-card p-2 sm:px-3 sm:py-2">
          <input
            type="text"
            readOnly
            value={revealedKey.raw_key}
            className="flex-1 bg-transparent font-mono text-xs outline-none select-all min-w-0 py-1"
          />
          <button
            onClick={copyToClipboard}
            className={`flex items-center justify-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-medium text-white transition-colors ${
              copied ? "bg-green-600" : "bg-blue-600 hover:bg-blue-700"
            }`}
          >
            {copied ? <Check size={12} /> : <Copy size={12} />}
            {copied ? "Copied!" : "Copy"}
          </button>
        </div>
        <button
          onClick={() => setRevealedKey(null)}
          className="self-start text-xs text-muted-foreground underline underline-offset-2 hover:text-foreground"
        >
          I&apos;ve saved this key safely
        </button>
      </div>
    </div>
  );
}
