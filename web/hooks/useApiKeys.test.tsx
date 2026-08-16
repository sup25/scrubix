import type { ReactNode } from "react";
import { renderHook, waitFor, act } from "@testing-library/react";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { http, HttpResponse } from "msw";
import { describe, it, expect } from "vitest";
import { server } from "@/test/server";
import { useApiKeys } from "./useApiKeys";

function wrapper({ children }: { children: ReactNode }) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return (
    <QueryClientProvider client={client}>{children}</QueryClientProvider>
  );
}

describe("useApiKeys", () => {
  it("lists keys, then reflects a newly created key after invalidation", async () => {
    let created = false;

    server.use(
      http.get("*/api-keys", () =>
        HttpResponse.json(
          created
            ? [
                {
                  id: "1",
                  name: "ci",
                  key_prefix: "sk-scrubix-a1b2",
                  created_at: "2026-01-01",
                },
              ]
            : [],
        ),
      ),
      http.post("*/api-keys", () => {
        created = true;
        return HttpResponse.json({
          id: "1",
          name: "ci",
          key_prefix: "sk-scrubix-a1b2",
          raw_key: "sk-scrubix-full-raw-key",
          created_at: "2026-01-01",
        });
      }),
    );

    const { result } = renderHook(() => useApiKeys(), { wrapper });

    await waitFor(() => expect(result.current.isLoading).toBe(false));
    expect(result.current.keys).toEqual([]);

    await act(async () => {
      await result.current.createKey("ci");
    });

    await waitFor(() => expect(result.current.keys).toHaveLength(1));
    expect(result.current.revealedKey?.raw_key).toBe("sk-scrubix-full-raw-key");
  });
});
