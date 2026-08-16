import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, it, expect, vi } from "vitest";

vi.mock("next/navigation", () => ({
  useRouter: () => ({ push: vi.fn() }),
}));

vi.mock("@/lib/AuthContext", () => ({
  useAuth: () => ({ login: vi.fn() }),
}));

import RegisterPage from "./page";

describe("RegisterPage", () => {
  it("blocks submission and shows an error when passwords don't match", async () => {
    const user = userEvent.setup();
    render(<RegisterPage />);

    await user.type(screen.getByPlaceholderText("Acme Inc"), "Acme Inc");
    await user.type(
      screen.getByPlaceholderText("you@company.com"),
      "a@b.com",
    );
    await user.type(
      screen.getByPlaceholderText("At least 8 characters"),
      "password123",
    );
    await user.type(
      screen.getByPlaceholderText("Re-enter your password"),
      "different123",
    );
    await user.click(screen.getByRole("button", { name: /create account/i }));

    expect(
      await screen.findByText("Passwords do not match"),
    ).toBeInTheDocument();
  });
});
