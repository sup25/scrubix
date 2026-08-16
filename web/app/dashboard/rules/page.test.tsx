import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { http, HttpResponse } from "msw";
import { describe, it, expect } from "vitest";
import { server } from "@/test/server";
import RulesPage from "./page";

function renderWithClient(ui: React.ReactElement) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(
    <QueryClientProvider client={client}>{ui}</QueryClientProvider>,
  );
}

describe("RulesPage — generate from examples", () => {
  it("populates the pattern field with the generated pattern", async () => {
    server.use(
      http.get("*/redaction-rules", () => HttpResponse.json([])),
      http.post("*/redaction-rules/generate", () =>
        HttpResponse.json({ pattern: "EMP-\\d{4}" }),
      ),
    );

    const user = userEvent.setup();
    renderWithClient(<RulesPage />);

    await user.click(screen.getByText(/generate from examples/i));
    await user.type(
      screen.getByPlaceholderText(/EMP-1234/),
      "EMP-1234\nEMP-5678",
    );
    await user.click(screen.getByRole("button", { name: /generate pattern/i }));

    expect(await screen.findByDisplayValue("EMP-\\d{4}")).toBeInTheDocument();
  });

  it("shows an error message when generation fails", async () => {
    server.use(
      http.get("*/redaction-rules", () => HttpResponse.json([])),
      http.post("*/redaction-rules/generate", () =>
        HttpResponse.json(
          { error: "couldn't generate a reliable pattern" },
          { status: 422 },
        ),
      ),
    );

    const user = userEvent.setup();
    renderWithClient(<RulesPage />);

    await user.click(screen.getByText(/generate from examples/i));
    await user.type(
      screen.getByPlaceholderText(/EMP-1234/),
      "EMP-1234\nEMP-5678",
    );
    await user.click(screen.getByRole("button", { name: /generate pattern/i }));

    expect(
      await screen.findByText(/couldn't generate a reliable pattern/i),
    ).toBeInTheDocument();
  });

  it("blocks generation client-side with fewer than 2 examples", async () => {
    server.use(http.get("*/redaction-rules", () => HttpResponse.json([])));

    const user = userEvent.setup();
    renderWithClient(<RulesPage />);

    await user.click(screen.getByText(/generate from examples/i));
    await user.type(screen.getByPlaceholderText(/EMP-1234/), "EMP-1234");
    await user.click(screen.getByRole("button", { name: /generate pattern/i }));

    expect(
      await screen.findByText(/enter at least 2 examples/i),
    ).toBeInTheDocument();
  });
});
